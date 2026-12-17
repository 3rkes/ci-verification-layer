package snapshotread

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/coverageinput"
)

func emptyRoster(n int) (Expected, Fixture) {
	stamp := time.Unix(1700000000, 0)
	b := coverageinput.Binding{Repo: "fixture/repo", Head: strings.Repeat("a", 40), Runner: "go", Run: "run", Attempt: "1"}
	w := Expected{Binding: b, InventoryID: "suite", Tests: make([]string, n), Earliest: stamp}
	for i := range w.Tests {
		w.Tests[i] = fmt.Sprintf("test-%04d", i)
	}

	e := coverageinput.Evidence{Binding: b, InventoryID: "suite", Usable: true, Tests: make([]coverageinput.Test, n)}
	for i := range e.Tests {
		e.Tests[i] = coverageinput.Test{ID: fmt.Sprintf("test-%04d", i), Coverage: []string{}}
	}
	return w, Fixture{Evidence: e, MeasuredAt: stamp}
}

func readEmptyRoster(w Expected, f Fixture) Result {
	now := w.Earliest.Add(time.Minute)
	ctx := fixedDeadline{context.Background(), now.Add(time.Second)}
	return read(ctx, w, ready(f), func() time.Time { return now })
}

func requireCompleteEmptyRoster(t *testing.T, r Result) {
	t.Helper()
	if r.FullSuite() || r.Reason != "" || r.Evidence == nil {
		t.Fatalf("expected complete evidence, got %+v", r)
	}
	if n := len(r.Evidence.Tests); n != 8192 {
		t.Fatalf("got %d tests, want 8192", n)
	}
	for i, test := range r.Evidence.Tests {
		want := fmt.Sprintf("test-%04d", i)
		if test.ID != want || test.Coverage == nil || len(test.Coverage) != 0 {
			t.Fatalf("test %d: got %q with coverage %#v, want %q with measured empty coverage", i, test.ID, test.Coverage, want)
		}
	}
}

func requireInvalidEmptyRoster(t *testing.T, r Result) {
	t.Helper()
	if !r.FullSuite() || r.Reason != Invalid || r.Evidence != nil {
		t.Fatalf("expected Invalid full suite with nil evidence, got %+v", r)
	}
}

func TestReadMeasuredEmptyRosterLimit(t *testing.T) {
	w, f := emptyRoster(8192)
	requireCompleteEmptyRoster(t, readEmptyRoster(w, f))

	w, f = emptyRoster(8193)
	requireInvalidEmptyRoster(t, readEmptyRoster(w, f))
}

func TestReadMissingTailCoverage(t *testing.T) {
	w, f := emptyRoster(8192)
	last := &f.Evidence.Tests[len(f.Evidence.Tests)-1]
	last.Coverage = nil
	requireInvalidEmptyRoster(t, readEmptyRoster(w, f))

	last.Coverage = []string{}
	requireCompleteEmptyRoster(t, readEmptyRoster(w, f))
}
