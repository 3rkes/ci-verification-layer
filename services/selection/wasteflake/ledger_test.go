package wasteflake

import (
	"math"
	"testing"
)

func TestRetryAttribution(t *testing.T) {
	k := Key{"example/widgets", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "pytest", "run-11", "attempt-1", "tests/test_user.py::test_login", 1}
	eight, five := int64(8), int64(5)
	failure := Observation{k, "failed", "2026-11-01T10:00:00Z", &eight, nil}
	pass := Observation{k, "passed", "2026-11-01T10:00:01Z", &five, nil}
	pass.TestAttempt++
	events := []Observation{failure, pass, failure}
	unknown := Attribute(events, nil)
	if !unknown.Incomplete || unknown.KnownFlakyMS != nil || len(unknown.Entries) != 2 || unknown.Entries[k].Redeliveries != 1 {
		t.Fatalf("unknown: %+v", unknown)
	}
	classified := map[Key]string{k: "flaky"}
	measured := Attribute(events, classified)
	if measured.KnownFlakyMS == nil || *measured.KnownFlakyMS != 8 || measured.Entries[k].Observations[0].Result != "failed" || measured.Entries[pass.Key].Observations[0].Result != "passed" {
		t.Fatalf("classified: %+v", measured)
	}
	conflict := pass
	conflict.Key = k
	for _, pair := range [][]Observation{{failure, conflict}, {conflict, failure}} {
		r := Attribute(pair, classified)
		obs := r.Entries[k].Observations
		if !r.Incomplete || r.KnownFlakyMS != nil || len(obs) != 2 || obs[0].Result != pair[0].Result || obs[1].Result != pair[1].Result {
			t.Fatalf("conflict: %+v", r)
		}
	}
	missing := failure
	missing.DurationMS = nil
	r := Attribute([]Observation{missing}, classified)
	if !r.Incomplete || r.KnownFlakyMS != nil || len(r.Entries[k].Observations) != 1 {
		t.Fatalf("missing duration: %+v", r)
	}
	missing.TestAttempt = 0
	r = Attribute([]Observation{missing}, classified)
	if !r.Incomplete || len(r.MissingIdentity) != 1 || r.MissingIdentity[0].Result != "failed" {
		t.Fatalf("missing identity: %+v", r)
	}
}

func TestSubtotalBoundary(t *testing.T) {
	for _, tc := range []struct {
		name     string
		extra    int64
		overflow bool
	}{
		{"exact", 1, false}, {"overflow", 2, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			large := int64(math.MaxInt64 - 1)
			first := Observation{Key: Key{"example/widgets", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "pytest", "run-11", "attempt-1", "tests/test_user.py::test_login", 1}, Result: "failed", ObservedAt: "2026-11-01T10:00:00Z", DurationMS: &large}
			second := first
			second.TestAttempt++
			second.DurationMS = &tc.extra
			classifications := map[Key]string{first.Key: "flaky", second.Key: "flaky"}
			for _, events := range [][]Observation{{first, second}, {second, first}} {
				r := Attribute(events, classifications)
				if len(r.Entries) != 2 || r.Incomplete != tc.overflow {
					t.Fatalf("unexpected report: %+v", r)
				}
				for _, ev := range events {
					entry := r.Entries[ev.Key]
					if entry == nil || len(entry.Observations) != 1 || entry.Observations[0].Result != "failed" {
						t.Fatalf("missing failure for %v", ev.Key)
					}
				}
				if tc.overflow {
					if r.KnownFlakyMS != nil {
						t.Fatalf("overflow produced %d", *r.KnownFlakyMS)
					}
				} else if r.KnownFlakyMS == nil || *r.KnownFlakyMS != math.MaxInt64 {
					t.Fatal("exact MaxInt64 subtotal required")
				}
			}
		})
	}
}

func TestAttributeFreezesObservations(t *testing.T) {
	duration := int64(8)
	coverage := []string{"widget.go"}
	clean := Observation{
		Key:    Key{"example/widgets", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "pytest", "run-11", "attempt-1", "login", 1},
		Result: "failed", DurationMS: &duration, Coverage: coverage,
	}
	first := clean
	first.TestAttempt++
	second := first
	second.Result = "passed"
	missing := clean
	missing.TestID = ""

	r := Attribute([]Observation{clean, clean, first, second, second, missing}, map[Key]string{
		clean.Key: "flaky", first.Key: "flaky",
	})
	duration, coverage[0] = 99, "reused.go"
	a, b := r.Entries[clean.Key], r.Entries[first.Key]
	if !r.Incomplete || len(r.Entries) != 2 || a == nil || b == nil ||
		len(a.Observations) != 1 || len(b.Observations) != 2 || len(r.MissingIdentity) != 1 ||
		a.Redeliveries != 1 || b.Redeliveries != 1 {
		t.Fatalf("unexpected ledger: %+v", r)
	}

	rows := []Observation{a.Observations[0], b.Observations[0], b.Observations[1], r.MissingIdentity[0]}
	for i, row := range rows {
		if row.DurationMS == nil || *row.DurationMS != 8 || len(row.Coverage) != 1 || row.Coverage[0] != "widget.go" {
			t.Fatalf("row %d changed after source reuse: %+v", i, row)
		}
	}
	for i, row := range rows {
		*row.DurationMS, row.Coverage[0] = 42, "edited.go"
		if duration != 99 || coverage[0] != "reused.go" {
			t.Fatalf("editing row %d changed the source", i)
		}
		for j, sibling := range rows {
			if i != j && (*sibling.DurationMS != 8 || sibling.Coverage[0] != "widget.go") {
				t.Fatalf("editing row %d changed row %d", i, j)
			}
		}
		if r.KnownFlakyMS == nil || *r.KnownFlakyMS != 8 {
			t.Fatal("expected only the clean 8 ms measurement")
		}
		*row.DurationMS, row.Coverage[0] = 8, "widget.go"
	}
}

func TestAttributePreservesNilEvidence(t *testing.T) {
	absent := Observation{Key: Key{"example/widgets", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "pytest", "run-11", "attempt-1", "login", 1}}
	empty := absent
	empty.Coverage = []string{}
	zero := absent
	zero.DurationMS = new(int64)
	r := Attribute([]Observation{absent, empty, zero, empty}, nil)
	e := r.Entries[absent.Key]
	if e == nil || len(e.Observations) != 3 || e.Redeliveries != 1 {
		t.Fatalf("unexpected variants: %+v", e)
	}
	rows := e.Observations
	if rows[0].DurationMS != nil || rows[0].Coverage != nil || rows[1].Coverage == nil ||
		len(rows[1].Coverage) != 0 || rows[2].DurationMS == nil || *rows[2].DurationMS != 0 {
		t.Fatalf("lost nil distinctions: %+v", rows)
	}
}
