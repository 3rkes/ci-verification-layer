package wastehistorycancelwalk_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	reader "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestReaderCancelBetweenPages(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	query := reader.Query{Repo: "fixture/one", From: from, To: from.Add(30 * 24 * time.Hour)}
	budget := reader.Budget{Requests: 10, Pages: 5, Elapsed: time.Minute}

	const runs = "GET https://history.invalid/repos/fixture/one/actions/runs"
	gets := []string{
		runs + "?page=1",
		runs + "/10/attempts/1/jobs?page=1",
		runs + "/10/attempts/1/jobs?page=2",
		runs + "/10/attempts/2/jobs?page=1",
		runs + "/20/attempts/1/jobs?page=1",
	}
	jobs := func(run, attempt, page int, final bool, id int) string {
		return fmt.Sprintf(`{"Repo":"fixture/one","Run":%d,"Attempt":%d,"Page":%d,"Final":%t,"Rows":[
 {"ID":"%d","Status":"completed","Start":"2026-01-02T01:00:00Z","End":"2026-01-02T01:01:00Z","Runner":"linux"}]}`, run, attempt, page, final, id)
	}
	replies := map[string]string{
		gets[0]: `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[
 {"ID":10,"Attempts":2,"Workflow":"ci","Created":"2026-01-02T00:00:00Z"},
 {"ID":20,"Attempts":1,"Workflow":"ci","Created":"2026-01-02T00:00:00Z"}]}`,
		gets[1]: jobs(10, 1, 1, false, 101),
		gets[2]: jobs(10, 1, 2, true, 102),
		gets[3]: jobs(10, 2, 1, true, 103),
		gets[4]: jobs(20, 1, 1, true, 104),
	}
	keys := []reader.Key{
		{Run: 10, Attempt: 1, Job: 101},
		{Run: 10, Attempt: 1, Job: 102},
		{Run: 10, Attempt: 2, Job: 103},
		{Run: 20, Attempt: 1, Job: 104},
	}

	check := func(stop bool, wantGets []string, wantKeys []reader.Key, reason string) {
		t.Helper()
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var trace []string
		fake := transport(func(r *http.Request) (*http.Response, error) {
			get := r.Method + " " + r.URL.String()
			trace = append(trace, get)
			body, ok := replies[get]
			if !ok {
				return nil, fmt.Errorf("unexpected request %s", get)
			}
			if err := r.Context().Err(); err != nil {
				t.Errorf("%s already cancelled: %v", get, err)
			}
			if stop && get == gets[1] {
				cancel()
				if err := r.Context().Err(); err != context.Canceled {
					t.Errorf("request context after parent cancellation: %v", err)
				}
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
		})
		got := reader.ListJobAttempts(ctx, query, fake, true, budget)
		if !slices.Equal(trace, wantGets) || got.Calls != len(trace) {
			t.Errorf("stop=%t: Calls=%d trace=%q, want %q", stop, got.Calls, trace, wantGets)
		}
		var observed []reader.Key
		for _, record := range got.Records {
			observed = append(observed, record.Key)
		}
		if !slices.Equal(observed, wantKeys) || got.Complete != (!stop) || got.Reason != reason {
			t.Errorf("stop=%t: got %+v, want keys %v complete=%t reason=%q", stop, got, wantKeys, !stop, reason)
		}
	}
	check(true, gets[:2], keys[:1], "cancelled")
	check(false, gets, keys, "")
}
