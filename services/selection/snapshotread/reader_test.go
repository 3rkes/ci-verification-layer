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

// Move the reported deadline into the past after admission to model a late
// success before the context timer has delivered its notification.
type delayed struct{ context.Context }

func (d delayed) Deadline() (time.Time, bool) { return time.Now().Add(5 * time.Millisecond), true }
func TestDeadlineAndAbsence(t *testing.T) {
	w, f := fixtures()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	c := make(chan Fixture)
	close(c)
	check(t, Read(ctx, w, c), Missing)
	check(t, Read(context.Background(), w, ready(f)), Invalid)
	unbuffered := make(chan Fixture)
	check(t, Read(delayed{ctx}, w, func() chan Fixture {
		go func() { time.Sleep(20 * time.Millisecond); unbuffered <- f }()
		return unbuffered
	}()), Late)
	short, stop := context.WithTimeout(ctx, time.Millisecond)
	defer stop()
	check(t, Read(short, w, make(chan Fixture)), Late)
	cancel()
	check(t, Read(ctx, w, ready(f)), Canceled)
}
