// Package wasteflake attributes observed time in offline, normalized test evidence.
package wasteflake

import (
	"math"
	"reflect"
	"slices"
)

// Key is the immutable identity from test-events.v1.
type Key struct {
	Repo, HeadSHA, Runner, RunID, RunAttemptID, TestID string
	TestAttempt                                        int
}

// Observation represents the remaining fields of a normalized v1 event.
// Nil duration represents incomplete evidence and differs from measured zero.
type Observation struct {
	Key
	Result, ObservedAt string
	DurationMS         *int64
	Coverage           []string
}

type Entry struct {
	Observations []Observation
	Redeliveries int
}

type Report struct {
	Entries         map[Key]*Entry
	MissingIdentity []Observation
	// KnownFlakyMS is the subtotal of unambiguous, independently classified observations.
	// Nil means no eligible measurement or an unrepresentable subtotal.
	KnownFlakyMS *int64
	Incomplete   bool
}

func snapshotObservation(ev Observation) Observation {
	if ev.DurationMS != nil {
		duration := *ev.DurationMS
		ev.DurationMS = &duration
	}
	ev.Coverage = slices.Clone(ev.Coverage)
	return ev
}

// Attribute takes validated event fields and independently supplied occurrence classifications.
// The caller must bind both inputs to one exact job execution before calling Attribute.
// Matrix jobs may share all seven event-key fields.
// No classification is inferred from the order or outcomes of retries.
func Attribute(events []Observation, classifications map[Key]string) Report {
	r := Report{Entries: make(map[Key]*Entry), Incomplete: len(events) == 0}
	for _, ev := range events {
		k := ev.Key
		if k.Repo == "" || k.HeadSHA == "" || k.Runner == "" || k.RunID == "" || k.RunAttemptID == "" || k.TestID == "" || k.TestAttempt < 1 {
			r.MissingIdentity = append(r.MissingIdentity, snapshotObservation(ev))
			r.Incomplete = true
			continue
		}
		e := r.Entries[k]
		if e == nil {
			e = &Entry{}
			r.Entries[k] = e
		}
		if slices.ContainsFunc(e.Observations, func(prior Observation) bool { return reflect.DeepEqual(prior, ev) }) {
			e.Redeliveries++
		} else {
			e.Observations = append(e.Observations, snapshotObservation(ev))
		}
	}
	var total int64
	for k, e := range r.Entries {
		ev := e.Observations[0]
		if len(e.Observations) != 1 || ev.DurationMS == nil || *ev.DurationMS < 0 {
			r.Incomplete = true
			continue
		}
		switch classifications[k] {
		case "flaky":
			if *ev.DurationMS > math.MaxInt64-total {
				r.KnownFlakyMS = nil
				r.Incomplete = true
				return r // All occurrence rows were retained before summing.
			}
			total += *ev.DurationMS
			r.KnownFlakyMS = &total
		case "non_flaky":
		default:
			r.Incomplete = true
		}
	}
	return r
}
