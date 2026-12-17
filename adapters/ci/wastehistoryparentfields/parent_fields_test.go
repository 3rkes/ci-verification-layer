package wastehistoryparentfields_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

const (
	root    = "GET https://history.invalid/repos/fixture/one/actions/runs"
	parents = root + "?page=1"
	first   = root + "/1/attempts/1/jobs?page=1"
	sibling = root + "/2/attempts/1/jobs?page=1"
	valid   = `{"ID":1,"Attempts":1,"Workflow":"build","Created":"2026-11-01T00:00:00Z"}`
)

type provider struct {
	parent string
	calls  []string
}

func (p *provider) RoundTrip(req *http.Request) (*http.Response, error) {
	call := req.Method + " " + req.URL.String()
	p.calls = append(p.calls, call)
	var body string
	switch call {
	case parents:
		body = `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[` + p.parent + `,{"ID":2,"Attempts":1,"Workflow":"lint","Created":"2026-11-01T00:00:00Z"}]}`
	case first, sibling:
		run := 1
		if call == sibling {
			run = 2
		}
		body = fmt.Sprintf(`{"Repo":"fixture/one","Run":%d,"Attempt":1,"Page":1,"Final":true,"Rows":[{"ID":"%d","Status":"completed","Start":"2026-11-01T00:01:00Z","End":"2026-11-01T00:02:00Z","Runner":"linux"}]}`, run, run*10)
	default:
		return nil, fmt.Errorf("unexpected call %q", call)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func observation(run int, workflow string) history.Observation {
	return history.Observation{
		Repo: "fixture/one", Workflow: workflow,
		Key: history.Key{Run: run, Attempt: 1, Job: run * 10},
		Job: history.Job{ID: fmt.Sprint(run * 10), Status: "completed", Start: "2026-11-01T00:01:00Z", End: "2026-11-01T00:02:00Z", Runner: "linux"},
	}
}

func checkParents(t *testing.T, parent, reason string, calls []string, records ...history.Observation) {
	t.Helper()
	p := &provider{parent: parent}
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	q := history.Query{Repo: "fixture/one", From: from, To: from.AddDate(0, 0, 30)}
	got := history.ListJobAttempts(context.Background(), q, p, true, history.Budget{Requests: 10, Pages: 3, Elapsed: time.Minute})
	if got.Calls != len(calls) || !slices.Equal(p.calls, calls) {
		t.Errorf("Calls=%d trace=%q, want %q", got.Calls, p.calls, calls)
	}
	if got.Complete != (reason == "") || got.Reason != reason || !slices.Equal(got.Records, records) {
		t.Errorf("result=%+v, want Complete=%t Reason=%q Records=%+v", got, reason == "", reason, records)
	}
}

func TestMalformedParentPreservesSibling(t *testing.T) {
	// Keep duplicate keys in the wire JSON, including an identical repeated value.
	for _, tc := range []struct{ name, old, replacement string }{
		{"duplicate_id", `"ID":1`, `"ID":1,"ID":1`},
		{"case_alias", `"Attempts"`, `"attempts"`},
		{"canonical_and_alias", `"Workflow":"build"`, `"Workflow":"other","workflow":"build"`},
		{"missing_created", `,"Created":"2026-11-01T00:00:00Z"`, ""},
		{"null_workflow", `"build"`, "null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := strings.Replace(valid, tc.old, tc.replacement, 1)
			checkParents(t, parent, "malformed", []string{parents, sibling}, observation(2, "lint"))
		})
	}
}

func TestCorrectedParentsFetchBothAttempts(t *testing.T) {
	checkParents(t, valid, "", []string{parents, first, sibling}, observation(1, "build"), observation(2, "lint"))
}
