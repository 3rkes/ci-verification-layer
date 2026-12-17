package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"testing"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

const retryStart = "2026-11-30T23:59:59Z"

type retryEvidenceReplay struct {
	replay
	missing bool
	trace   []string
}

func (f *retryEvidenceReplay) RoundTrip(req *http.Request) (*http.Response, error) {
	f.trace = append(f.trace, req.Method+" "+req.URL.String())
	resp, err := f.replay.RoundTrip(req)
	if err != nil || req.URL.RequestURI() != root+"/1/attempts/2/jobs?page=1" {
		return resp, err
	}
	defer resp.Body.Close()
	var jobs []history.Job
	p := page{Rows: &jobs}
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return nil, err
	}
	if len(jobs) != 1 || jobs[0] != job("1", retryStart, "2026-12-01T00:00:01Z") {
		return nil, fmt.Errorf("unexpected retry fixture: %+v", jobs)
	}
	jobs[0].End = jobs[0].Start
	if f.missing {
		jobs[0].End = ""
	}
	data, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	resp.Body = io.NopCloser(bytes.NewReader(data))
	return resp, nil
}

func TestCaptureRetryEvidence(t *testing.T) {
	const runs = "GET https://history.invalid/repos/fixture/one/actions/runs"
	wantTrace := []string{
		runs + "?page=1",
		runs + "/1/attempts/1/jobs?page=1",
		runs + "/1/attempts/1/jobs?page=2",
		runs + "/1/attempts/2/jobs?page=1",
	}
	for _, tc := range []struct {
		name    string
		missing bool
		seconds any
		timed   float64
	}{
		{"measured zero", false, 0.0, 2},
		{"missing end", true, nil, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &retryEvidenceReplay{missing: tc.missing}
			var out bytes.Buffer
			if err := runCapture(context.Background(), &out, f); err != nil {
				t.Fatalf("capture: %v, trace %v", err, f.trace)
			}
			if !slices.Equal(f.trace, wantTrace) {
				t.Fatalf("GETs = %v, want %v", f.trace, wantTrace)
			}
			var got map[string]any
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			rows, ok := got["Executions"].([]any)
			if !ok || len(rows) != 4 {
				t.Fatalf("want four executions, got %s", &out)
			}
			for i, w := range []struct {
				attempt, id float64
				begin       string
				seconds     any
				reason      string
			}{
				{1, 1, start, 61.0, ""},
				{1, 2, start, nil, ""},
				{1, 3, start, nil, "invalid_interval"},
				{2, 1, retryStart, tc.seconds, ""},
			} {
				row, ok := rows[i].(map[string]any)
				if !ok {
					t.Fatalf("execution %d is not an object: %v", i, rows[i])
				}
				checkRetryFields(t, row, map[string]any{
					"Repo": repo, "Workflow": "wf", "Run": 1.0, "Attempt": w.attempt, "Job": w.id,
					"Start": w.begin, "Seconds": w.seconds, "DurationReason": w.reason,
				})
			}
			// A zero retry subtotal in an incomplete capture cannot establish a window-wide zero.
			checkRetryFields(t, got, map[string]any{
				"ReaderCalls": 4.0, "FakeCalls": 4.0, "Deliveries": 5.0,
				"Timed": tc.timed, "ObservedSeconds": 61.0, "RetrySeconds": 0.0,
				"Complete": false, "Reason": "invalid_interval", "FullSeconds": nil, "ActualBill": nil,
			})
		})
	}
}

func checkRetryFields(t *testing.T, got, want map[string]any) {
	t.Helper()
	for key, expected := range want {
		if value, present := got[key]; !present {
			t.Errorf("missing %s in %v", key, got)
		} else if value != expected {
			t.Errorf("%s = %#v, want %#v in %v", key, value, expected, got)
		}
	}
}
