package coveragebuilder

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/coverageinput"
)

func localFixture(t *testing.T) (Local, coverageinput.FullRun, [][]byte) {
	t.Helper()
	run := coverageinput.FullRun{Binding: coverageinput.Binding{Repo: "fixture/unit", Head: strings.Repeat("a", 40), Runner: "pytest", Run: "full", Attempt: "1"}, InventoryID: "suite", Inventory: []string{"tests/t.py::test_case[a b]", "empty"}, Complete: true, CoverageComplete: true}
	return Local{t.TempDir()}, run, [][]byte{delivery(t, run, run.Inventory[0], []string{"src/a"}), delivery(t, run, "empty", []string{})}
}

func TestLocalBoundary(t *testing.T) {
	l, run, events := localFixture(t)
	ctx := context.Background()
	mem := memoryStore{}
	want, err := Build(ctx, mem, run, events)
	if err != nil {
		t.Fatal(err)
	}
	ref, err := l.Save(ctx, run, events)
	if err != nil || ref != want {
		t.Fatal(ref, err)
	}
	m := Measurement{ref, time.Now().Add(-time.Minute)}
	got := l.Read(ctx, m, run, time.Hour, len(mem[ref]))
	e := got.Evidence
	if got.FullSuite || !bytes.Equal(got.Payload, mem[ref]) || sha256.Sum256(got.Payload) != ref.Digest || !e.Usable || e.Binding != run.Binding || e.InventoryID != run.InventoryID || len(e.Tests) != 2 || e.Tests[0].ID != "empty" || e.Tests[0].Coverage == nil || len(e.Tests[0].Coverage) != 0 || e.Tests[1].ID != run.Inventory[0] || !slices.Equal(e.Tests[1].Coverage, []string{"src/a"}) {
		t.Fatal("invalid provider-boundary evidence", got)
	}
	fallback := func(ctx context.Context, m Measurement, r coverageinput.FullRun, limit int) {
		t.Helper()
		v := l.Read(ctx, m, r, time.Hour, limit)
		if !v.FullSuite || v.Evidence.Usable || v.Evidence.Tests != nil || v.Payload != nil {
			t.Fatal("partial result", v)
		}
	}
	for _, change := range []func(*coverageinput.FullRun){
		func(r *coverageinput.FullRun) { r.Inventory = []string{"empty", "replacement"} },
		func(r *coverageinput.FullRun) { r.InventoryID = "different" },
		func(r *coverageinput.FullRun) { r.Repo = "other" },
		func(r *coverageinput.FullRun) { r.Head = strings.Repeat("b", 40) },
		func(r *coverageinput.FullRun) { r.Runner = "go" },
		func(r *coverageinput.FullRun) { r.Run = "other" },
		func(r *coverageinput.FullRun) { r.Attempt = "2" },
		func(r *coverageinput.FullRun) { r.CoverageComplete = false },
	} {
		other := run
		change(&other)
		fallback(ctx, m, other, localBytes)
	}
	for _, at := range []time.Time{time.Time{}, time.Now().Add(-2 * time.Hour), time.Now().Add(time.Hour)} {
		fallback(ctx, Measurement{ref, at}, run, localBytes)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	fallback(cancelled, m, run, localBytes)
	fallback(ctx, m, run, len(mem[ref])-1)
	name := l.filename(ref)
	if err := os.WriteFile(name, bytes.Repeat([]byte{'x'}, localBytes+1), 0600); err != nil {
		t.Fatal(err)
	}
	fallback(ctx, m, run, localBytes+10)
	if err := os.WriteFile(name, bytes.Repeat([]byte{'x'}, len(mem[ref])), 0600); err != nil {
		t.Fatal(err)
	}
	fallback(ctx, m, run, localBytes)
	if err := os.Remove(name); err != nil {
		t.Fatal(err)
	}
	fallback(ctx, m, run, localBytes)
	if ref, err := l.Save(ctx, run, [][]byte{events[0], delivery(t, run, "empty", nil)}); err == nil || ref != (Reference{}) {
		t.Fatal("published unknown coverage")
	}
}

func TestLocalPreCompactionLimit(t *testing.T) {
	l, run, events := localFixture(t)
	// Repeated covered rows cost two entries each. Two empty deliveries cost one each.
	raw := make([][]byte, 0, 4097)
	for i := 0; i < 4095; i++ {
		raw = append(raw, events[0])
	}
	raw = append(raw, events[1], events[1])
	if _, err := l.Save(context.Background(), run, raw); err != nil {
		t.Fatal(err)
	}
	l.Directory = t.TempDir()
	rejectSave(t, l, run, append(raw, events[1]))
}

func rejectSave(t *testing.T, l Local, run coverageinput.FullRun, events [][]byte) {
	t.Helper()
	ref, err := l.Save(context.Background(), run, events)
	if err == nil || ref != (Reference{}) {
		t.Fatal("unexpected reference", ref)
	}
	files, err := os.ReadDir(l.Directory)
	if err != nil || len(files) != 0 {
		t.Fatal("unexpected persisted data", err, len(files))
	}
}

func TestLocalRecordByteLimit(t *testing.T) {
	l, run, events := localFixture(t)
	ctx := context.Background()
	paths := make([]string, 1100)
	for i := range paths {
		paths[i] = fmt.Sprintf("p%04d", i)
	}
	build := func() int {
		events[0] = delivery(t, run, run.Inventory[0], paths)
		mem := memoryStore{}
		ref, err := Build(ctx, mem, run, events)
		if err != nil {
			t.Fatal(err)
		}
		return len(mem[ref])
	}
	missing := localBytes - build()
	for i := range paths {
		n := min(1000, missing)
		paths[i] += strings.Repeat("x", n)
		missing -= n
	}
	if missing != 0 || build() != localBytes {
		t.Fatal("invalid equality fixture")
	}
	ref, err := l.Save(ctx, run, events)
	if err != nil || l.Read(ctx, Measurement{ref, time.Now()}, run, time.Hour, localBytes).FullSuite {
		t.Fatal("equality rejected", err)
	}
	paths[len(paths)-1] += "x"
	if build() != localBytes+1 {
		t.Fatal("invalid one-over fixture")
	}
	l.Directory = t.TempDir()
	rejectSave(t, l, run, events)
}
