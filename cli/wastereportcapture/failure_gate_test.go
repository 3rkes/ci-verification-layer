package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"
)

type unavailableTailReplay struct {
	replay
	status   int
	requests []string
}

func (f *unavailableTailReplay) RoundTrip(r *http.Request) (*http.Response, error) {
	f.requests = append(f.requests, r.Method+" "+r.URL.String())
	resp, err := f.replay.RoundTrip(r)
	if err == nil && len(f.requests) == 4 {
		// Keep the real replay body and accounting even on failure.
		resp.StatusCode = f.status
	}
	return resp, err
}

type unavailableTailWriter struct {
	data   bytes.Buffer
	writes int
}

func (w *unavailableTailWriter) Write(p []byte) (int, error) {
	w.writes++
	return w.data.Write(p)
}

func TestCaptureUnavailableTail(t *testing.T) {
	const base = "GET https://history.invalid/repos/fixture/one/actions/runs"
	want := []string{
		base + "?page=1",
		base + "/1/attempts/1/jobs?page=1",
		base + "/1/attempts/1/jobs?page=2",
		base + "/1/attempts/2/jobs?page=1",
	}
	for _, status := range []int{http.StatusServiceUnavailable, http.StatusOK} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			f := &unavailableTailReplay{status: status}
			var out unavailableTailWriter
			err := runCapture(context.Background(), &out, f)
			calls, deliveries := f.counts()
			if !slices.Equal(f.requests, want) || calls != len(f.requests) || deliveries != 5 {
				t.Fatalf("requests=%v calls=%d deliveries=%d, want %v and five deliveries", f.requests, calls, deliveries, want)
			}
			if status == http.StatusServiceUnavailable {
				if err == nil || out.writes != 0 {
					t.Fatalf("503 returned error %v and made %d writes, want error and zero writes", err, out.writes)
				}
				return
			}
			if err != nil || out.writes != 1 {
				t.Fatalf("200 returned error %v and made %d writes, want success and one write", err, out.writes)
			}
			var got capture
			if err := json.Unmarshal(out.data.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.ReaderCalls != calls || got.FakeCalls != calls || got.Deliveries != deliveries || got.RetrySeconds != 2 {
				t.Fatalf("unexpected capture: %+v", got)
			}
			for _, row := range got.Executions {
				if row.Run == 1 && row.Attempt == 2 && row.Job == 1 && row.Seconds != nil && *row.Seconds == 2 {
					return
				}
			}
			t.Fatalf("missing retry in %+v", got.Executions)
		})
	}
}
