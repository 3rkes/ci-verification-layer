package wastehistoryfetch_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type middleAttemptGapTransport struct {
	pages transport
	calls []string
}

func (m *middleAttemptGapTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	m.calls = append(m.calls, r.Method+" "+r.URL.RequestURI())
	return m.pages.RoundTrip(r)
}

func TestMiddleAttemptGap(t *testing.T) {
	const third = root + "/1/attempts/3/jobs?page=1"
	wantCalls := []string{
		"GET " + root + "?page=1",
		"GET " + first,
		"GET " + retry,
		"GET " + third,
	}
	start := from.Format(time.RFC3339)
	pages := transport{
		root + "?page=1": pg(0, 0, 1, true, []run{{ID: 1, Attempts: 3, Workflow: "wf", Created: start}}),
	}
	jobPage := func(attempt int) reply {
		job := item("7", from.Add(time.Duration(attempt)*time.Hour).Format(time.RFC3339))
		job.End = from.Add(time.Duration(attempt)*time.Hour + time.Minute).Format(time.RFC3339)
		return pg(1, attempt, 1, true, []history.Job{job})
	}
	pages[first] = jobPage(1)
	pages[third] = jobPage(3)

	check := func(t *testing.T, complete bool, reason string, attempts ...int) {
		t.Helper()
		tr := &middleAttemptGapTransport{pages: pages}
		got := history.ListJobAttempts(context.Background(), window, tr, true, limits)
		if !slices.Equal(tr.calls, wantCalls) || got.Calls != len(tr.calls) {
			t.Errorf("requests = %q, reported calls = %d, want %q", tr.calls, got.Calls, wantCalls)
		}
		if got.Complete != complete || got.Reason != reason {
			t.Errorf("complete = %t, reason = %q, want %t, %q", got.Complete, got.Reason, complete, reason)
		}
		if len(got.Records) != len(attempts) {
			t.Fatalf("records = %+v, want attempts %v", got.Records, attempts)
		}
		for i, a := range attempts {
			want := history.Key{Run: 1, Attempt: a, Job: 7}
			record := got.Records[i]
			if record.Key != want || record.Job.Start != from.Add(time.Duration(a)*time.Hour).Format(time.RFC3339) {
				t.Errorf("record %d = %+v, want key %+v with its original job", i, record, want)
			}
		}
	}

	// The fixture transport returns an error for the absent attempt 2 response.
	t.Run("gap", func(t *testing.T) { check(t, false, "missing_page", 1, 3) })
	pages[retry] = jobPage(2)
	t.Run("restored", func(t *testing.T) { check(t, true, "", 1, 2, 3) })
}
