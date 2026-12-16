package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"testing"
)

const fractionalRetryStart = "2026-11-30T23:59:59.875Z"

type fractionalRetryReplay struct {
	replay
	fractional bool
	requests   []string
}

func (f *fractionalRetryReplay) RoundTrip(r *http.Request) (*http.Response, error) {
	f.requests = append(f.requests, r.Method+" "+r.URL.String())
	resp, err := f.replay.RoundTrip(r)
	if err != nil || !f.fractional || r.URL.RequestURI() != root+"/1/attempts/2/jobs?page=1" {
		return resp, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	body = bytes.Replace(body, []byte("2026-11-30T23:59:59Z"), []byte(fractionalRetryStart), 1)
	body = bytes.Replace(body, []byte("2026-12-01T00:00:01Z"), []byte("2026-12-01T00:00:00.125Z"), 1)
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return resp, nil
}

func TestCaptureFractionalRetry(t *testing.T) {
	const runs = "GET https://history.invalid/repos/fixture/one/actions/runs"
	wantRequests := []string{runs + "?page=1", runs + "/1/attempts/1/jobs?page=1", runs + "/1/attempts/1/jobs?page=2", runs + "/1/attempts/2/jobs?page=1"}
	read := func(fractional bool) capture {
		t.Helper()
		f := &fractionalRetryReplay{fractional: fractional}
		var out bytes.Buffer
		if err := runCapture(context.Background(), &out, f); err != nil {
			t.Fatalf("fractional=%t: %v, requests %v", fractional, err, f.requests)
		}
		var got struct {
			capture
			FullSeconds, ActualBill json.RawMessage
		}
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(f.requests, wantRequests) || got.ReaderCalls != len(f.requests) || got.FakeCalls != len(f.requests) || f.calls != len(f.requests) {
			t.Fatalf("requests %v, reader=%d fake=%d replay=%d", f.requests, got.ReaderCalls, got.FakeCalls, f.calls)
		}
		if got.Complete || got.Reason != "invalid_interval" || got.Timed != 2 || string(got.FullSeconds) != "null" || string(got.ActualBill) != "null" {
			t.Fatalf("unexpected capture: %s", out.String())
		}
		return got.capture
	}
	want := read(false)
	if want.RetrySeconds != 2 || want.ObservedSeconds != 63 {
		t.Fatalf("unexpected baseline: %+v", want)
	}
	// Only the retry interval and its contributions to the totals may change.
	retries := 0
	for i := range want.Executions {
		row := &want.Executions[i]
		if row.Attempt != 2 {
			continue
		}
		retries++
		if row.Start != "2026-11-30T23:59:59Z" || row.Seconds == nil || *row.Seconds != 2 {
			t.Fatalf("unexpected baseline retry: %+v", row)
		}
		row.Start = fractionalRetryStart
		*row.Seconds = 0.25
	}
	if retries != 1 {
		t.Fatalf("got %d retries, want 1", retries)
	}
	want.RetrySeconds = 0.25
	want.ObservedSeconds = 61.25
	got := read(true)
	if !reflect.DeepEqual(got, want) {
		actual, _ := json.Marshal(got)
		expected, _ := json.Marshal(want)
		t.Fatalf("got %s\nwant %s", actual, expected)
	}
}
