package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"testing"
)

type countedOutput struct {
	buffer bytes.Buffer
	writes int
}

func (w *countedOutput) Write(p []byte) (int, error) {
	w.writes++
	return w.buffer.Write(p)
}

type observedBody struct {
	io.ReadCloser
	eof bool
}

func (b *observedBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if err == io.EOF {
		b.eof = true
	}
	return n, err
}

const firstJobs = root + "/1/attempts/1/jobs?page=1"
const secondJobs = root + "/1/attempts/1/jobs?page=2"

type interruptedReplay struct {
	replay
	cancel  context.CancelFunc
	paths   []string
	pageOne *observedBody
}

func (f *interruptedReplay) RoundTrip(r *http.Request) (*http.Response, error) {
	path := r.URL.RequestURI()
	f.paths = append(f.paths, path)
	if path == secondJobs {
		if f.pageOne == nil || !f.pageOne.eof {
			return nil, errors.New("page two requested before reading page one")
		}
		f.cancel()
	}
	resp, err := f.replay.RoundTrip(r)
	if path == firstJobs && err == nil {
		f.pageOne = &observedBody{ReadCloser: resp.Body}
		resp.Body = f.pageOne
	}
	return resp, err
}

func TestInterruptedReplayCannotReusePriorCapture(t *testing.T) {
	var prior countedOutput
	if err := run(&prior); err != nil {
		t.Fatal(err)
	}
	var got capture
	if err := json.Unmarshal(prior.buffer.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Complete || got.Reason != "invalid_interval" || len(got.Executions) != 4 ||
		got.ReaderCalls != 4 || got.Deliveries != 5 || got.ObservedSeconds != 63 || got.RetrySeconds != 2 {
		t.Fatalf("unexpected first capture: %+v", got)
	}
	for _, out := range []*countedOutput{&prior, new(countedOutput)} {
		before, writes := out.buffer.String(), out.writes
		ctx, cancel := context.WithCancel(context.Background())
		f := &interruptedReplay{cancel: cancel}
		err := runCapture(ctx, out, f)
		cancel()
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("interrupted capture returned %v", err)
		}
		want := []string{root + "?page=1", firstJobs, secondJobs}
		if !reflect.DeepEqual(f.paths, want) || f.calls != 2 || f.deliveries != 1 {
			t.Fatalf("interrupted traversal: paths=%v calls=%d deliveries=%d", f.paths, f.calls, f.deliveries)
		}
		if out.writes != writes || out.buffer.String() != before {
			t.Fatalf("interrupted capture changed output (prior writes %d, now %d)", writes, out.writes)
		}
	}
}
