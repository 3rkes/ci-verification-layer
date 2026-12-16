package wastehistoryfetch_test

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type queryBoundsTransport struct {
	trace []string
}

func (tr *queryBoundsTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	tr.trace = append(tr.trace, req.Method+" "+req.URL.String())
	const page = `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[]}`
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(page))}, nil
}

func TestReaderQueryBounds(t *testing.T) {
	from := time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	offset := time.FixedZone("UTC+01", 3600)
	budget := history.Budget{Requests: 4, Pages: 4, Elapsed: time.Minute}
	for _, tc := range []struct {
		name     string
		from, to time.Time
		valid    bool
	}{
		{"exact UTC", from, to, true},
		{"one nanosecond short", from, to.Add(-time.Nanosecond), false},
		{"one nanosecond long", from, to.Add(time.Nanosecond), false},
		{"reversed", to, from, false},
		{"offset start", from.In(offset), to, false},
		{"offset end", from, to.In(offset), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tr := new(queryBoundsTransport)
			q := history.Query{Repo: "fixture/one", From: tc.from, To: tc.to}
			got := history.ListJobAttempts(context.Background(), q, tr, true, budget)

			wantReason := "invalid_query"
			var wantTrace []string
			if tc.valid {
				wantReason = ""
				wantTrace = []string{"GET https://history.invalid/repos/fixture/one/actions/runs?page=1"}
			}
			if got.Complete != tc.valid || got.Reason != wantReason || len(got.Records) != 0 {
				t.Errorf("got %+v, want complete=%t reason=%q and no records", got, tc.valid, wantReason)
			}
			if got.Calls != len(tr.trace) || !slices.Equal(tr.trace, wantTrace) {
				t.Errorf("Calls=%d trace=%q, want %d calls matching %q", got.Calls, tr.trace, len(wantTrace), wantTrace)
			}
		})
	}
}
