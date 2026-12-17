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

type invalidRetryReplay struct {
	trace      []string
	deliveries int
}

func (f *invalidRetryReplay) counts() (int, int) {
	return len(f.trace), f.deliveries
}

func (f *invalidRetryReplay) RoundTrip(req *http.Request) (*http.Response, error) {
	f.trace = append(f.trace, req.Method+" "+req.URL.String())
	p := page{Repo: repo, Page: 1, Final: true}
	switch req.URL.RequestURI() {
	case root + "?page=1":
		p.Rows = []map[string]any{{"ID": 1, "Attempts": 2, "Workflow": "wf", "Created": "2026-10-20T00:00:00Z"}}
	case root + "/1/attempts/1/jobs?page=1":
		p.Run, p.Attempt, p.Final, p.Rows = 1, 1, false, []history.Job{job("1", start, "2026-11-01T00:00:10Z")}
	case root + "/1/attempts/1/jobs?page=2":
		p.Run, p.Attempt, p.Page, p.Rows = 1, 1, 2, []history.Job{job("2", start, "2026-11-01T00:00:03Z")}
	case root + "/1/attempts/2/jobs?page=1":
		p.Run, p.Attempt, p.Rows = 1, 2, []history.Job{job("1", "2026-11-02T00:00:10Z", "2026-11-02T00:00:09Z")}
	default:
		return nil, fmt.Errorf("unexpected request %s", req.URL)
	}
	data, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	if jobs, ok := p.Rows.([]history.Job); ok {
		f.deliveries += len(jobs)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(data))}, nil
}

func TestInvalidRetry(t *testing.T) {
	const runs = "GET https://history.invalid/repos/fixture/one/actions/runs"
	wantTrace := []string{
		runs + "?page=1",
		runs + "/1/attempts/1/jobs?page=1",
		runs + "/1/attempts/1/jobs?page=2",
		runs + "/1/attempts/2/jobs?page=1",
	}
	f := new(invalidRetryReplay)
	var out bytes.Buffer
	err := runCapture(context.Background(), &out, f)
	if !slices.Equal(f.trace, wantTrace) {
		t.Errorf("requests = %v, want %v", f.trace, wantTrace)
	}
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for field, want := range map[string]string{
		"ReaderCalls": "4", "FakeCalls": "4", "Deliveries": "3",
		"Timed": "2", "ObservedSeconds": "13", "RetrySeconds": "0",
		"Complete": "false", "Reason": `"invalid_interval"`, "FullSeconds": "null", "ActualBill": "null",
	} {
		if string(got[field]) != want {
			t.Errorf("%s = %s, want %s", field, got[field], want)
		}
	}
	var rows []struct {
		history.Key
		Repo, Workflow          string
		Seconds, DurationReason json.RawMessage
	}
	if err := json.Unmarshal(got["Executions"], &rows); err != nil {
		t.Fatal(err)
	}
	// Raw JSON distinguishes explicit null from both an omitted field and measured zero.
	want := map[history.Key]struct{ seconds, reason string }{
		{Run: 1, Attempt: 1, Job: 1}: {"10", `""`},
		{Run: 1, Attempt: 1, Job: 2}: {"3", `""`},
		{Run: 1, Attempt: 2, Job: 1}: {"null", `"invalid_interval"`},
	}
	if len(rows) != len(want) {
		t.Fatalf("want three executions, got %s", got["Executions"])
	}
	for _, row := range rows {
		w, ok := want[row.Key]
		if !ok || row.Repo != "fixture/one" || row.Workflow != "wf" {
			t.Fatalf("unexpected or duplicate execution: %+v", row)
		}
		delete(want, row.Key)
		if string(row.Seconds) != w.seconds || string(row.DurationReason) != w.reason {
			t.Errorf("%+v seconds/reason = %s/%s, want %s/%s", row.Key, row.Seconds, row.DurationReason, w.seconds, w.reason)
		}
	}
}
