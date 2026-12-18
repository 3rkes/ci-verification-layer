package missdetect

import (
	"strings"
	"testing"
	"time"
)

func TestSyntheticTimeline(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	at := start.Add(22 * time.Hour)
	clock := func() time.Time { return at }
	d := Decision{"example/repo", strings.Repeat("a", 40), "go", "decision", 1}
	run := Run{"nightly", "1"}
	first := Key{d, run, "omitted", 1}
	fail := Event{Key: first, Result: "failed", ObservedAt: at.Format(time.RFC3339)}
	retry := fail
	retry.Attempt++
	retry.Result = "passed"
	second := fail
	second.Attempt = 3
	second.Result = "error"
	selected := fail
	selected.Test = "selected"
	r := Report{d, run, "inventory", true, []Event{fail, fail, retry, second, selected}}
	s := Snapshot{Decision: d, Inventory: "inventory", Complete: true,
		Runs: map[Run]bool{run: true}, Reports: []Report{r},
		Selected: map[string]bool{"omitted": false, "selected": true},
		Flaky: map[Key]string{first: "flaky"}}
	pending := Detect(s, clock)
	if pending.Total == nil || *pending.Total != 2 || pending.Misses[0].Attribution.Status != "pending" {
		t.Fatalf("initial misses: %+v", pending)
	}
	at = start.Add(23 * time.Hour)
	cause := strings.Repeat("b", 40)
	s.Candidates = map[Key][]string{first: {cause}, second.Key: {cause, cause}}
	got := Detect(s, clock)
	if got.EvaluatedAt != at || got.EvaluatedAt.Sub(start) >= 24*time.Hour || len(got.Misses) != 2 {
		t.Fatalf("fixture timeline: %+v", got)
	}
	for i, key := range []Key{first, second.Key} {
		m := got.Misses[i]
		if m.Key != key || m.Attribution != (Attribution{"attributed", cause}) ||
			m.ObservedAt != fail.ObservedAt || m.Flaky != pending.Misses[i].Flaky {
			t.Fatalf("occurrence %d: %+v", i, m)
		}
	}
	if got.Misses[0].Flaky != "flaky" || got.Misses[1].Flaky != "unknown" {
		t.Fatal(got.Misses)
	}
	other := fail
	other.RunAttempt = "2"
	s.Runs[other.Run] = true
	unbound := fail
	unbound.ID = "different"
	conflict := fail
	conflict.DurationMS++
	s.Reports = append(s.Reports, Report{d, other.Run, "inventory", false, []Event{other}},
		Report{d, run, "inventory", true, []Event{unbound, conflict}})
	s.Candidates[first] = []string{cause, d.Head}
	got = Detect(s, clock)
	if got.Total != nil || len(got.Misses) != 3 || len(got.Conflicts) != 1 ||
		got.Conflicts[0] != first || got.Misses[0].Attribution.Status != "pending" ||
		got.Misses[2].Key != other.Key {
		t.Fatalf("partial evidence: %+v", got)
	}
}
