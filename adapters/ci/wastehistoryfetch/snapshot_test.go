package wastehistoryfetch_test

import (
	"context"
	"encoding/json"
	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
	"slices"
	"strings"
	"testing"
	"time"
)

var from = time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
var window = history.Query{Repo: repo, From: from, To: from.AddDate(0, 0, 30)}
var limits = history.Budget{Requests: 20, Pages: 5, Elapsed: time.Second}

const first = root + "/1/attempts/1/jobs?page=1"
const retry = root + "/1/attempts/2/jobs?page=1"

func pg(r, a, n int, final bool, rows any) reply {
	b, err := json.Marshal(map[string]any{"Repo": repo, "Run": r, "Attempt": a, "Page": n, "Final": final, "Rows": rows})
	if err != nil {
		panic(err)
	}
	return reply{200, string(b)}
}
func item(id, start string) history.Job {
	return history.Job{ID: id, Status: "completed", Start: start, Runner: "linux"}
}
func fixture() transport {
	old := run{1, 2, "wf", "2026-09-01T00:00:00Z"}
	j := item("1", from.Format(time.RFC3339))
	return transport{root + "?page=1": pg(0, 0, 1, false, []run{old}), root + "?page=2": pg(0, 0, 2, true, []run{old}),
		first: pg(1, 1, 1, true, []history.Job{item("1", old.Created)}),
		retry: pg(1, 2, 1, false, []history.Job{j}), root + "/1/attempts/2/jobs?page=2": pg(1, 2, 2, true, []history.Job{j, item("2", window.To.Format(time.RFC3339))})}
}
func TestOlderParentRetryAndBoundaries(t *testing.T) {
	r := history.ListJobAttempts(context.Background(), window, fixture(), true, limits)
	if !r.Complete || r.Calls != 5 || len(r.Records) != 1 || r.Records[0].Key != (history.Key{Run: 1, Attempt: 2, Job: 1}) || r.Records[0].Job.End != "" {
		t.Fatal(r)
	}
}
func TestIncompletePreservesKnown(t *testing.T) {
	last := root + "/1/attempts/2/jobs?page=2"
	for _, tc := range []struct {
		name string
		edit func(transport)
		keep int
	}{
		{"missing", func(f transport) { delete(f, last) }, 1},
		{"malformed", func(f transport) { f[last] = reply{200, "{"} }, 1},
		{"rateLimit", func(f transport) { f[last] = reply{429, ""} }, 1},
		{"foreignRepo", func(f transport) {
			f[last] = reply{200, `{"Repo":"fixture/other","Page":2,"Run":1,"Attempt":2,"Final":true,"Rows":[]}`}
		}, 1},
		{"missingFinal", func(f transport) {
			f[last] = reply{200, `{"Repo":"fixture/one","Page":2,"Run":1,"Attempt":2,"Rows":[]}`}
		}, 1},
		{"conflict", func(f transport) {
			f[last] = pg(1, 2, 2, true, []history.Job{item("1", window.To.Format(time.RFC3339)), item("3", from.Format(time.RFC3339))})
		}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fixture()
			tc.edit(f)
			r := history.ListJobAttempts(context.Background(), window, f, true, limits)
			if r.Complete || r.Reason == "" || len(r.Records) != tc.keep {
				t.Fatal(r)
			}
			if tc.name == "conflict" && r.Records[0].Key.Job != 3 {
				t.Fatal(r)
			}
		})
	}
}
func TestBudgetsRetentionAndScope(t *testing.T) {
	for _, tc := range []struct {
		name     string
		b        history.Budget
		retained bool
	}{
		{"request", history.Budget{Requests: 4, Pages: 5, Elapsed: time.Second}, true}, {"page", history.Budget{Requests: 20, Pages: 2, Elapsed: time.Second}, true}, {"time", history.Budget{Requests: 20, Pages: 5, Elapsed: time.Nanosecond}, true}, {"retention", limits, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := history.ListJobAttempts(context.Background(), window, fixture(), tc.retained, tc.b)
			if (tc.name == "request" || tc.name == "page") && r.Reason != "budget" {
				t.Fatalf("expected budget reason, got %q", r.Reason)
			}
			if r.Complete || r.Calls > tc.b.Requests {
				t.Fatal(r)
			}
		})
	}
	q := window
	q.Repo = "fixture/One"
	r := history.ListJobAttempts(context.Background(), q, fixture(), true, limits)
	if r.Complete || r.Calls != 0 {
		t.Fatal(r)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r = history.ListJobAttempts(ctx, window, fixture(), true, limits)
	if r.Complete || r.Calls != 0 {
		t.Fatal(r)
	}
}

func TestAmbiguousPagePreservesPriorObservation(t *testing.T) {
	const path = root + "/1/attempts/2/jobs?page=2"
	for _, tc := range []struct{ name, original, replacement string }{
		{"duplicateFinal", `"Final":true`, `"Final":false,"Final":true`},
		{"caseFinal", `"Final":true`, `"final":false,"Final":true`},
		{"duplicateRepo", `"Repo":"fixture/one"`, `"Repo":"foreign","Repo":"fixture/one"`},
		{"caseAttempt", `"Attempt":2`, `"attempt":3,"Attempt":2`},
		{"missingRun", `,"Run":1`, ""},
		{"nullPage", `"Page":2`, `"Page":null`},
		{"ambiguousJob", `"ID":"1"`, `"id":"9","ID":"1"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fixture()
			v := f[path]
			edited := strings.Replace(v.body, tc.original, tc.replacement, 1)
			if edited == v.body {
				t.Fatal("fixture mutation missed")
			}
			f[path] = reply{200, edited}
			r := history.ListJobAttempts(context.Background(), window, f, true, limits)
			if r.Complete || r.Reason != "malformed" || len(r.Records) != 1 || r.Records[0].Key != (history.Key{Run: 1, Attempt: 2, Job: 1}) {
				t.Fatal(r)
			}
		})
	}
}

func intervalSnapshot(rows ...history.Job) history.Result {
	parent := run{1, 1, "wf", from.Format(time.RFC3339)}
	pages := transport{root + "?page=1": pg(0, 0, 1, true, []run{parent}), first: pg(1, 1, 1, true, rows)}
	return history.ListJobAttempts(context.Background(), window, pages, true, limits)
}

func TestReversedEndIsPartialAndPreservesSibling(t *testing.T) {
	checkInvalidEnd(t, from.Add(-time.Nanosecond).Format(time.RFC3339Nano))
}

func TestMalformedAndNonUTCEnds(t *testing.T) {
	for _, tc := range []struct{ name, end string }{
		{"malformed", "invalidZ"},
		{"non_UTC", "2026-11-01T02:00:01+02:00"},
	} {
		t.Run(tc.name+"/in_window", func(t *testing.T) { checkInvalidEnd(t, tc.end) })
		t.Run(tc.name+"/outside_window", func(t *testing.T) {
			j := item("1", window.To.Format(time.RFC3339))
			j.End = tc.end
			r := intervalSnapshot(j)
			if r.Complete || r.Reason != "malformed" || len(r.Records) != 0 {
				t.Fatal(r)
			}
		})
	}
}

func checkInvalidEnd(t *testing.T, end string) {
	t.Helper()
	invalid := item("1", from.Format(time.RFC3339))
	invalid.End = end
	sibling := item("2", invalid.Start)
	sibling.End = from.Add(time.Second).Format(time.RFC3339)
	r := intervalSnapshot(invalid, invalid, sibling)
	invalid.End = ""
	want := []history.Observation{
		{Repo: repo, Workflow: "wf", Key: history.Key{Run: 1, Attempt: 1, Job: 1}, Job: invalid, DurationReason: history.InvalidInterval},
		{Repo: repo, Workflow: "wf", Key: history.Key{Run: 1, Attempt: 1, Job: 2}, Job: sibling},
	}
	if r.Complete || r.Reason != "invalid_interval" || !slices.Equal(r.Records, want) {
		t.Fatal(r)
	}
}

func TestAbsentEndRemainsUnmeasured(t *testing.T) {
	j := item("1", from.Format(time.RFC3339))
	r := intervalSnapshot(j)
	if !r.Complete || r.Reason != "" || len(r.Records) != 1 || r.Records[0].DurationReason != "" || r.Records[0].Job != j || r.Records[0].Job.End != "" {
		t.Fatal(r)
	}
}

func TestEqualValidatedTimesRepresentMeasuredZero(t *testing.T) {
	j := item("1", from.Format(time.RFC3339))
	j.End = from.Format("2006-01-02T15:04:05.000Z")
	r := intervalSnapshot(j)
	if !r.Complete || r.Reason != "" || len(r.Records) != 1 || r.Records[0].DurationReason != "" || r.Records[0].Job != j {
		t.Fatal(r)
	}
	start, errStart := time.Parse(time.RFC3339Nano, r.Records[0].Job.Start)
	end, errEnd := time.Parse(time.RFC3339Nano, r.Records[0].Job.End)
	if errStart != nil || errEnd != nil || end.Sub(start) != 0 {
		t.Fatal(r)
	}
}

func TestPositiveElapsedJobFromOfflineReader(t *testing.T) {
	j := item("4", from.Format(time.RFC3339))
	j.End = from.Add(37 * time.Second).Format(time.RFC3339)
	r := intervalSnapshot(j)
	if !r.Complete || r.Reason != "" || r.Calls != 2 || len(r.Records) != 1 {
		t.Fatal(r)
	}
	row := r.Records[0]
	if row.Repo != repo || row.Workflow != "wf" || row.Key != (history.Key{Run: 1, Attempt: 1, Job: 4}) || row.Job != j {
		t.Fatal(row)
	}
}

func TestReaderRequiresInjectedTransport(t *testing.T) {
	r := history.ListJobAttempts(context.Background(), window, nil, true, limits)
	if r.Complete || r.Reason != "missing_transport" || r.Calls != 0 {
		t.Fatal(r)
	}
}

// Model the five #283 deliveries in the reader's numeric identity space.
func TestPinnedCaptureRoster(t *testing.T) {
	start := from.Format(time.RFC3339)
	build := item("1", start)
	build.End = from.Add(61 * time.Second).Format(time.RFC3339)
	missing := item("2", start)
	reversed := item("3", start)
	reversed.End = from.Add(-time.Second).Format(time.RFC3339)
	retried := item("1", window.To.Add(-time.Second).Format(time.RFC3339))
	retried.End = window.To.Add(time.Second).Format(time.RFC3339)
	f := transport{
		root + "?page=1":                   pg(0, 0, 1, true, []run{{1, 2, "wf", "2026-10-20T00:00:00Z"}}),
		first:                              pg(1, 1, 1, false, []history.Job{build}),
		root + "/1/attempts/1/jobs?page=2": pg(1, 1, 2, true, []history.Job{build, missing, reversed}),
		retry:                              pg(1, 2, 1, true, []history.Job{retried}),
	}
	result := history.ListJobAttempts(context.Background(), window, f, true, limits)
	reversed.End = ""
	want := []history.Observation{
		{Repo: repo, Workflow: "wf", Key: history.Key{Run: 1, Attempt: 1, Job: 1}, Job: build},
		{Repo: repo, Workflow: "wf", Key: history.Key{Run: 1, Attempt: 1, Job: 2}, Job: missing},
		{Repo: repo, Workflow: "wf", Key: history.Key{Run: 1, Attempt: 1, Job: 3}, Job: reversed, DurationReason: history.InvalidInterval},
		{Repo: repo, Workflow: "wf", Key: history.Key{Run: 1, Attempt: 2, Job: 1}, Job: retried},
	}
	if result.Complete || result.Reason != "invalid_interval" || !slices.Equal(result.Records, want) {
		t.Fatalf("partial traversal and exact roster: %+v", result)
	}
	summarize := func(rows []history.Observation) (timed int, observed, retryTime time.Duration) {
		for _, row := range rows {
			if row.Job.End == "" {
				continue
			}
			begin, err := time.Parse(time.RFC3339Nano, row.Job.Start)
			if err != nil {
				t.Fatal(err)
			}
			end, err := time.Parse(time.RFC3339Nano, row.Job.End)
			if err != nil {
				t.Fatal(err)
			}
			elapsed := end.Sub(begin)
			timed++
			observed += elapsed
			if row.Key.Attempt == 2 {
				retryTime += elapsed
			}
		}
		return
	}
	timed, observed, retryTime := summarize(result.Records)
	if timed != 2 || observed != 63*time.Second || retryTime != 2*time.Second {
		t.Fatalf("timed=%d observed=%v retry=%v", timed, observed, retryTime)
	}
	t.Run("dropping_reversed_preserves_seconds_but_fails_roster", func(t *testing.T) {
		dropped := slices.Delete(slices.Clone(result.Records), 2, 3)
		_, seconds, _ := summarize(dropped)
		if seconds != observed || slices.Equal(dropped, want) {
			t.Fatal(dropped, seconds)
		}
	})
}
