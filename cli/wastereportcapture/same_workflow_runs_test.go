package main

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

func TestCaptureSameWorkflowDistinctRuns(t *testing.T) {
	const (
		repository = "fixture/one"
		base       = "GET https://history.invalid/repos/fixture/one/actions/runs"
		list       = base + "?page=1"
		first      = base + "/41/attempts/1/jobs?page=1"
		second     = base + "/52/attempts/1/jobs?page=1"
		third      = base + "/63/attempts/1/jobs?page=1"
	)
	type parent struct {
		ID, Attempts      int
		Workflow, Created string
	}
	a := parent{41, 1, "build", "2026-11-02T01:00:00Z"}
	b := parent{52, 1, "build", "2026-11-02T01:00:00Z"}
	c := parent{63, 1, "check", "2026-11-04T03:00:00Z"}
	shared := job("7", "2026-11-02T01:01:00Z", "2026-11-02T01:01:11Z")
	reversed := job("7", "2026-11-04T03:03:00Z", "2026-11-04T03:02:59Z")

	// Only the run ID distinguishes the two timed executions.
	eleven := 11.0
	want := capture{
		Complete: false, Reason: "invalid_interval", ReaderCalls: 4, FakeCalls: 4, Deliveries: 3,
		Timed: 2, ObservedSeconds: 22, RetrySeconds: 0,
		Executions: []execution{
			{Repo: repository, Workflow: "build", Key: history.Key{Run: 41, Attempt: 1, Job: 7}, Start: "2026-11-02T01:01:00Z", Seconds: &eleven},
			{Repo: repository, Workflow: "build", Key: history.Key{Run: 52, Attempt: 1, Job: 7}, Start: "2026-11-02T01:01:00Z", Seconds: &eleven},
			{Repo: repository, Workflow: "check", Key: history.Key{Run: 63, Attempt: 1, Job: 7}, Start: "2026-11-04T03:03:00Z", Seconds: nil, DurationReason: "invalid_interval"},
		},
	}
	for _, tc := range []struct {
		name  string
		rows  []parent
		trace []string
	}{
		{"forward", []parent{a, b, c}, []string{list, first, second, third}},
		{"reverse", []parent{c, b, a}, []string{list, third, second, first}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &workflowIdentityReplay{pages: map[string]page{
				list:   {Repo: repository, Page: 1, Final: true, Rows: tc.rows},
				first:  {Repo: repository, Run: 41, Attempt: 1, Page: 1, Final: true, Rows: []history.Job{shared}},
				second: {Repo: repository, Run: 52, Attempt: 1, Page: 1, Final: true, Rows: []history.Job{shared}},
				third:  {Repo: repository, Run: 63, Attempt: 1, Page: 1, Final: true, Rows: []history.Job{reversed}},
			}}
			var out bytes.Buffer
			if err := runCapture(context.Background(), &out, f); err != nil {
				t.Fatalf("runCapture: %v, trace %q", err, f.trace)
			}
			if !slices.Equal(f.trace, tc.trace) {
				t.Errorf("trace %q, want %q", f.trace, tc.trace)
			}
			var got capture
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				expected, _ := json.Marshal(want)
				t.Errorf("got %s\nwant %s", out.Bytes(), expected)
			}
		})
	}
}
