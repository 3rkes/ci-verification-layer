package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

type countDisagreementReplay struct {
	replay
	reported  int
	requests  []string
	successes int
	consulted bool
}

func (f *countDisagreementReplay) RoundTrip(req *http.Request) (*http.Response, error) {
	f.requests = append(f.requests, req.Method+" "+req.URL.String())
	resp, err := f.replay.RoundTrip(req)
	if err == nil && resp != nil && resp.StatusCode == http.StatusOK {
		f.successes++
	}
	return resp, err
}

func (f *countDisagreementReplay) counts() (int, int) {
	f.consulted = true
	calls, deliveries := f.replay.counts()
	if f.reported != 0 {
		calls = f.reported
	}
	return calls, deliveries
}

type countDisagreementWriter struct {
	data   bytes.Buffer
	writes int
}

func (w *countDisagreementWriter) Write(p []byte) (int, error) {
	w.writes++
	return w.data.Write(p)
}

func TestReplayCountDisagreement(t *testing.T) {
	const runs = "GET https://history.invalid/repos/fixture/one/actions/runs"
	want := []string{
		runs + "?page=1",
		runs + "/1/attempts/1/jobs?page=1",
		runs + "/1/attempts/1/jobs?page=2",
		runs + "/1/attempts/2/jobs?page=1",
	}
	for _, tc := range []struct {
		name     string
		reported int
	}{
		{"undercount", 3}, {"overcount", 5}, {"truthful", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &countDisagreementReplay{reported: tc.reported}
			var out countDisagreementWriter
			err := runCapture(context.Background(), &out, f)
			if !reflect.DeepEqual(f.requests, want) || f.successes != 4 {
				t.Fatalf("requests = %v, successes = %d, want four successful requests %v", f.requests, f.successes, want)
			}
			if calls, deliveries := f.replay.counts(); !f.consulted || calls != len(f.requests) || deliveries != 5 {
				t.Fatalf("counts consulted = %t, actual calls = %d, deliveries = %d", f.consulted, calls, deliveries)
			}
			if tc.reported != 0 {
				if err == nil || out.writes != 0 {
					t.Fatalf("reported %d calls: error = %v, writes = %d, want error and zero writes", tc.reported, err, out.writes)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var got capture
			if err := json.Unmarshal(out.data.Bytes(), &got); err != nil {
				t.Fatalf("expected one JSON capture: %v", err)
			}
			if got.ReaderCalls != 4 || got.FakeCalls != 4 || got.Deliveries != 5 {
				t.Fatalf("reader calls = %d, fake calls = %d, deliveries = %d, want 4, 4, 5", got.ReaderCalls, got.FakeCalls, got.Deliveries)
			}
		})
	}
}
