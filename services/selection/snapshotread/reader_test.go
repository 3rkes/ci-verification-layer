package snapshotread

import (
	"context"
	"github.com/3rkes/ci-verification-layer/services/selection/coverageinput"
	"strings"
	"testing"
	"time"
)

func fixtures() (Expected, Fixture) {
	b := coverageinput.Binding{Repo: "fixture/repo", Head: strings.Repeat("a", 40), Runner: "go", Run: "run", Attempt: "1"}
	stamp := time.Now().Add(-time.Minute)
	return Expected{b, "suite", []string{"A", "B"}, stamp}, Fixture{coverageinput.Evidence{Binding: b, InventoryID: "suite", Usable: true, Tests: []coverageinput.Test{{ID: "A", Coverage: []string{"src/a.go"}}, {ID: "B", Coverage: []string{}}}}, stamp}
}
func ready(f Fixture) chan Fixture { c := make(chan Fixture, 1); c <- f; return c }
func TestRead(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	w, f := fixtures()
	r := Read(ctx, w, ready(f))
	if r.FullSuite() || r.Reason != "" || r.Evidence.Tests[1].Coverage == nil {
		t.Fatal(r)
	}
	f.Evidence.Tests[0].Coverage[0] = "changed"
	if r.Evidence.Tests[0].Coverage[0] != "src/a.go" {
		t.Fatal("aliased producer")
	}
}
func TestFailures(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*Fixture)
		reason Reason
	}{
		{"repo", func(f *Fixture) { f.Evidence.Repo += "x" }, Invalid},
		{"head", func(f *Fixture) { f.Evidence.Head = strings.Repeat("b", 40) }, Invalid},
		{"runner", func(f *Fixture) { f.Evidence.Runner = "jest" }, Invalid},
		{"run", func(f *Fixture) { f.Evidence.Run += "x" }, Invalid},
		{"attempt", func(f *Fixture) { f.Evidence.Attempt += "x" }, Invalid},
		{"inventory", func(f *Fixture) { f.Evidence.InventoryID += "x" }, Invalid},
		{"membership", func(f *Fixture) { f.Evidence.Tests = f.Evidence.Tests[:1] }, Invalid},
		{"unknown", func(f *Fixture) { f.Evidence.Tests[0].Coverage = nil }, Invalid},
		{"path", func(f *Fixture) { f.Evidence.Tests[0].Coverage = []string{"../a"} }, Invalid},
		{"confidence", func(f *Fixture) { f.Evidence.Usable = false }, Invalid},
		{"stale", func(f *Fixture) { f.MeasuredAt = f.MeasuredAt.Add(-time.Second) }, Stale},
		{"future", func(f *Fixture) { f.MeasuredAt = time.Now().Add(time.Hour) }, Invalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w, f := fixtures()
			tt.change(&f)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			check(t, Read(ctx, w, ready(f)), tt.reason)
		})
	}
}
func check(t *testing.T, r Result, w Reason) {
	t.Helper()
	if !r.FullSuite() || r.Reason != w {
		t.Fatalf("got %+v, want %s fallback", r, w)
	}
}

// fixedDeadline models a deadline whose cancellation notification is still pending.
type fixedDeadline struct {
	context.Context
	at time.Time
}

func (c fixedDeadline) Deadline() (time.Time, bool) { return c.at, true }

func TestLateSuccess(t *testing.T) {
	w, f := fixtures()
	start := f.MeasuredAt.Add(time.Minute)
	ctx := fixedDeadline{context.Background(), start.Add(time.Second)}
	source := ready(f)
	// Admission sees the fixture queued. Receiving it advances the synthetic
	// clock to the deadline, where the matching fixture is still fresh.
	now := func() time.Time {
		if len(source) == 1 {
			return start
		}
		return ctx.at
	}
	check(t, read(ctx, w, source, now), Late)
	if len(source) != 0 {
		t.Fatal("fixture was not consumed")
	}
}

func TestDeadlineAndAbsence(t *testing.T) {
	w, f := fixtures()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	c := make(chan Fixture)
	close(c)
	check(t, Read(ctx, w, c), Missing)
	check(t, Read(context.Background(), w, ready(f)), Invalid)
	short, stop := context.WithTimeout(ctx, time.Millisecond)
	defer stop()
	check(t, Read(short, w, make(chan Fixture)), Late)
	cancel()
	check(t, Read(ctx, w, ready(f)), Canceled)
}
