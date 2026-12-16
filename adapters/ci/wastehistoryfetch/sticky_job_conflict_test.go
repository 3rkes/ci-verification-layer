package wastehistoryfetch_test

import (
	"context"
	"slices"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

func TestReaderDoesNotRestoreConflictedJobAfterReplay(t *testing.T) {
	parent := run{ID: 1, Attempts: 1, Workflow: "wf", Created: from.Format(time.RFC3339)}
	a := item("1", parent.Created)
	a.End = from.Add(time.Minute).Format(time.RFC3339)
	b := a
	b.Runner = "windows"
	sibling := a
	sibling.ID = "2"

	const jobs = root + "/1/attempts/1/jobs?page="
	pages := transport{
		root + "?page=1": pg(0, 0, 1, true, []run{parent}),
		jobs + "1":       pg(1, 1, 1, false, []history.Job{a}),
		jobs + "2":       pg(1, 1, 2, false, []history.Job{b}),
		jobs + "3":       pg(1, 1, 3, true, []history.Job{a, sibling}),
	}
	got := history.ListJobAttempts(context.Background(), window, pages, true, limits)
	if got.Calls != 4 {
		t.Fatalf("calls = %d, want one run page and three job pages", got.Calls)
	}
	if got.Complete || got.Reason != "conflict" {
		t.Fatalf("complete = %t, reason = %q, want incomplete with conflict", got.Complete, got.Reason)
	}
	want := []history.Observation{{Repo: repo, Workflow: parent.Workflow, Key: history.Key{Run: 1, Attempt: 1, Job: 2}, Job: sibling}}
	if !slices.Equal(got.Records, want) {
		t.Fatalf("records = %+v, want %+v", got.Records, want)
	}
}
