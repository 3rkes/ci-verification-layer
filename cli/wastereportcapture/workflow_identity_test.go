package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"slices"
	"testing"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type workflowIdentityReplay struct {
	pages      map[string]page
	trace      []string
	deliveries int
}

func (f *workflowIdentityReplay) counts() (int, int) {
	return len(f.trace), f.deliveries
}

func (f *workflowIdentityReplay) RoundTrip(req *http.Request) (*http.Response, error) {
	request := req.Method + " " + req.URL.String()
	f.trace = append(f.trace, request)
	p, ok := f.pages[request]
	if !ok {
		return nil, fmt.Errorf("unexpected request %q", request)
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

func TestCaptureWorkflowIdentity(t *testing.T) {
	const base = "GET https://history.invalid/repos/fixture/one/actions/runs"
	const repository = "fixture/one"
	type parent struct {
		ID, Attempts      int
		Workflow, Created string
	}
	parents := []parent{
		{41, 1, "build", "2026-11-02T01:00:00Z"},
		{52, 1, "lint", "2026-11-03T02:00:00Z"},
		{63, 1, "check", "2026-11-04T03:00:00Z"},
	}
	jobs := map[int]history.Job{
		41: {ID: "7", Status: "completed", Runner: "linux", Start: "2026-11-02T01:01:00Z", End: "2026-11-02T01:01:11Z"},
		52: {ID: "7", Status: "completed", Runner: "linux", Start: "2026-11-03T02:02:00Z", End: "2026-11-03T02:02:17Z"},
		63: {ID: "7", Status: "completed", Runner: "linux", Start: "2026-11-04T03:03:00Z", End: "2026-11-04T03:02:59Z"},
	}

	// Both traversals must produce the same records even though the GET order changes.
	eleven, seventeen := 11.0, 17.0
	want := capture{
		Complete: false, Reason: "invalid_interval", ReaderCalls: 4, FakeCalls: 4, Deliveries: 3,
		Timed: 2, ObservedSeconds: 28, RetrySeconds: 0,
		Executions: []execution{
			{Repo: repository, Workflow: "build", Key: history.Key{Run: 41, Attempt: 1, Job: 7}, Start: "2026-11-02T01:01:00Z", Seconds: &eleven},
			{Repo: repository, Workflow: "lint", Key: history.Key{Run: 52, Attempt: 1, Job: 7}, Start: "2026-11-03T02:02:00Z", Seconds: &seventeen},
			{Repo: repository, Workflow: "check", Key: history.Key{Run: 63, Attempt: 1, Job: 7}, Start: "2026-11-04T03:03:00Z", Seconds: nil, DurationReason: "invalid_interval"},
		},
	}
	for _, order := range []string{"forward", "reverse"} {
		t.Run(order, func(t *testing.T) {
			rows := slices.Clone(parents)
			if order == "reverse" {
				slices.Reverse(rows)
			}
			trace := []string{base + "?page=1"}
			f := &workflowIdentityReplay{pages: map[string]page{
				trace[0]: {Repo: repository, Page: 1, Final: true, Rows: rows},
			}}
			for _, p := range rows {
				request := fmt.Sprintf("%s/%d/attempts/1/jobs?page=1", base, p.ID)
				trace = append(trace, request)
				f.pages[request] = page{Repo: repository, Run: p.ID, Attempt: 1, Page: 1, Final: true, Rows: []history.Job{jobs[p.ID]}}
			}
			var out bytes.Buffer
			if err := runCapture(context.Background(), &out, f); err != nil {
				t.Fatalf("runCapture: %v, trace %q", err, f.trace)
			}
			var got capture
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(f.trace, trace) || got.ReaderCalls != len(f.trace) || got.FakeCalls != len(f.trace) {
				t.Errorf("trace %q, reader %d, replay %d, want %q", f.trace, got.ReaderCalls, got.FakeCalls, trace)
			}
			if !reflect.DeepEqual(got, want) {
				expected, _ := json.Marshal(want)
				t.Errorf("got %s\nwant %s", out.Bytes(), expected)
			}
		})
	}
}
