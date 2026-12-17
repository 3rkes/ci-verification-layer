package wastehistoryfetch_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	fetch "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type ambiguousJobFieldTransport struct {
	pages map[string]string
	calls []string
}

func (tr *ambiguousJobFieldTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	call := req.Method + " " + req.URL.String()
	tr.calls = append(tr.calls, call)
	page, ok := tr.pages[call]
	if !ok {
		return nil, fmt.Errorf("unexpected request %s", call)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(page))}, nil
}

func TestAmbiguousJobFieldIsolation(t *testing.T) {
	const runs = "GET https://history.invalid/repos/fixture/one/actions/runs"
	wantCalls := []string{runs + "?page=1", runs + "/42/attempts/1/jobs?page=1"}
	const runPage = `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[
 {"ID":42,"Attempts":1,"Workflow":"checks","Created":"2026-01-10T10:00:00Z"}]}`
	// Insert raw field text so both occurrences survive in the same object.
	const jobsPage = `{"Repo":"fixture/one","Run":42,"Attempt":1,"Page":1,"Final":true,"Rows":[
 {"ID":"71","Status":"completed","Start":"2026-01-10T10:01:00Z","End":"2026-01-10T10:04:00Z","Runner":"linux"},
 {"ID":"72","Status":"completed","Start":"2026-01-10T10:02:00Z",%s,"Runner":"linux"},
 {"ID":"73","Status":"completed","Start":"2026-01-10T10:03:00Z","End":"2026-01-10T10:08:00Z","Runner":"linux"}]}`
	const early = `"End":"2026-01-10T10:05:00Z"`
	const late = `"End":"2026-01-10T10:06:00Z"`
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	query := fetch.Query{Repo: "fixture/one", From: from, To: from.AddDate(0, 0, 30)}
	budget := fetch.Budget{Requests: 5, Pages: 4, Elapsed: time.Minute}
	observation := func(id int, start, end string) fetch.Observation {
		return fetch.Observation{Repo: "fixture/one", Workflow: "checks", Key: fetch.Key{Run: 42, Attempt: 1, Job: id},
			Job: fetch.Job{ID: fmt.Sprint(id), Status: "completed", Start: start, End: end, Runner: "linux"}}
	}
	first := observation(71, "2026-01-10T10:01:00Z", "2026-01-10T10:04:00Z")
	middle := observation(72, "2026-01-10T10:02:00Z", "2026-01-10T10:05:00Z")
	last := observation(73, "2026-01-10T10:03:00Z", "2026-01-10T10:08:00Z")
	siblings := []fetch.Observation{first, last}
	for _, tc := range []struct {
		name, fields string
		complete     bool
		reason       string
		records      []fetch.Observation
	}{
		{"early_then_late", early + "," + late, false, "malformed", siblings},
		{"late_then_early", late + "," + early, false, "malformed", siblings},
		{"case_alias", `"end":"2026-01-10T10:05:00Z"`, false, "malformed", siblings},
		{"null", `"End":null`, false, "malformed", siblings},
		{"canonical", early, true, "", []fetch.Observation{first, middle, last}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tr := &ambiguousJobFieldTransport{pages: map[string]string{
				wantCalls[0]: runPage,
				wantCalls[1]: fmt.Sprintf(jobsPage, tc.fields),
			}}
			got := fetch.ListJobAttempts(context.Background(), query, tr, true, budget)
			if !slices.Equal(tr.calls, wantCalls) {
				t.Errorf("requests = %q, want %q", tr.calls, wantCalls)
			}
			if got.Calls != len(tr.calls) {
				t.Errorf("Calls = %d, observed %d", got.Calls, len(tr.calls))
			}
			if got.Complete != tc.complete || got.Reason != tc.reason {
				t.Errorf("Complete = %t, Reason = %q, want %t, %q", got.Complete, got.Reason, tc.complete, tc.reason)
			}
			if !slices.Equal(got.Records, tc.records) {
				t.Errorf("Records = %+v, want %+v", got.Records, tc.records)
			}
		})
	}
}
