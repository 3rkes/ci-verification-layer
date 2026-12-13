package wastehistoryfetch

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

var from = time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
var window = query{repo, from, from.AddDate(0, 0, 30)}
var limits = budget{20, 5, time.Second}

const first = root + "/1/attempts/1/jobs?page=1"
const retry = root + "/1/attempts/2/jobs?page=1"

func pg(r, a, n int, final bool, rows any) reply {
	b, err := json.Marshal(map[string]any{"Repo": repo, "Run": r, "Attempt": a, "Page": n, "Final": final, "Rows": rows})
	if err != nil {
		panic(err)
	}
	return reply{200, string(b)}
}
func item(id, start string) job { return job{id, "completed", start, "", "linux"} }
func fixture() transport {
	old := run{1, 2, "wf", "2026-09-01T00:00:00Z"}
	j := item("1", from.Format(time.RFC3339))
	return transport{root + "?page=1": pg(0, 0, 1, false, []run{old}), root + "?page=2": pg(0, 0, 2, true, []run{old}),
		first: pg(1, 1, 1, true, []job{item("1", old.Created)}),
		retry: pg(1, 2, 1, false, []job{j}), root + "/1/attempts/2/jobs?page=2": pg(1, 2, 2, true, []job{j, item("2", window.To.Format(time.RFC3339))})}
}
func TestOlderParentRetryAndBoundaries(t *testing.T) {
	r := ListJobAttempts(context.Background(), window, fixture(), true, limits)
	if !r.Complete || r.Calls != 5 || len(r.Records) != 1 || r.Records[0].Key != (key{1, 2, 1}) || r.Records[0].Job.End != "" {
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
			f[last] = pg(1, 2, 2, true, []job{item("1", window.To.Format(time.RFC3339)), item("3", from.Format(time.RFC3339))})
		}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fixture()
			tc.edit(f)
			r := ListJobAttempts(context.Background(), window, f, true, limits)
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
		b        budget
		retained bool
	}{
		{"request", budget{4, 5, time.Second}, true}, {"page", budget{20, 2, time.Second}, true}, {"time", budget{20, 5, time.Nanosecond}, true}, {"retention", limits, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := ListJobAttempts(context.Background(), window, fixture(), tc.retained, tc.b)
			if r.Complete || r.Calls > tc.b.Requests {
				t.Fatal(r)
			}
		})
	}
	q := window
	q.Repo = "fixture/One"
	r := ListJobAttempts(context.Background(), q, fixture(), true, limits)
	if r.Complete || r.Calls != 0 {
		t.Fatal(r)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r = ListJobAttempts(ctx, window, fixture(), true, limits)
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
			r := ListJobAttempts(context.Background(), window, f, true, limits)
			if r.Complete || r.Reason != "malformed" || len(r.Records) != 1 || r.Records[0].Key != (key{1, 2, 1}) {
				t.Fatal(r)
			}
		})
	}
}

func intervalSnapshot(rows ...job) result {
	parent := run{1, 1, "wf", from.Format(time.RFC3339)}
	pages := transport{root + "?page=1": pg(0, 0, 1, true, []run{parent}), first: pg(1, 1, 1, true, rows)}
	return ListJobAttempts(context.Background(), window, pages, true, limits)
}

func TestReversedEndIsPartialAndPreservesSibling(t *testing.T) {
	invalid := item("1", from.Format(time.RFC3339))
	invalid.End = from.Add(-time.Nanosecond).Format(time.RFC3339Nano)
	sibling := item("2", invalid.Start)
	sibling.End = from.Add(time.Second).Format(time.RFC3339)
	r := intervalSnapshot(invalid, sibling)
	if r.Complete || r.Reason != "invalid_interval" || len(r.Records) != 1 || r.Records[0].Job != sibling {
		t.Fatal(r)
	}
}

func TestAbsentEndRemainsUnmeasured(t *testing.T) {
	j := item("1", from.Format(time.RFC3339))
	r := intervalSnapshot(j)
	if !r.Complete || r.Reason != "" || len(r.Records) != 1 || r.Records[0].Job != j || r.Records[0].Job.End != "" {
		t.Fatal(r)
	}
}

func TestEqualValidatedTimesRepresentMeasuredZero(t *testing.T) {
	j := item("1", from.Format(time.RFC3339))
	j.End = from.Format("2006-01-02T15:04:05.000Z")
	r := intervalSnapshot(j)
	if !r.Complete || r.Reason != "" || len(r.Records) != 1 || r.Records[0].Job != j {
		t.Fatal(r)
	}
	start, errStart := time.Parse(time.RFC3339Nano, r.Records[0].Job.Start)
	end, errEnd := time.Parse(time.RFC3339Nano, r.Records[0].Job.End)
	if errStart != nil || errEnd != nil || end.Sub(start) != 0 {
		t.Fatal(r)
	}
}
