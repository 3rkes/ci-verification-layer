package wasteflake

import (
	"maps"
	"reflect"
	"slices"
	"testing"
)

func TestClassificationConsensus1285(t *testing.T) {
	first := Key{Repo: "example/widgets", HeadSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Runner: "pytest", RunID: "run-1", RunAttemptID: "attempt-1", TestID: "test_cart", TestAttempt: 1}
	retry := first
	retry.TestAttempt = 2

	for _, tc := range []struct {
		name     string
		observed []Key
	}{
		{"both_observed", []Key{first, retry}},
		{"first_only", []Key{first}},
		{"retry_only", []Key{retry}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			makeReport := func() Report {
				report := Report{Entries: make(map[Key]*Entry)}
				for _, key := range tc.observed {
					report.Entries[key] = &Entry{Observations: []Observation{{Key: key, Result: "pass"}}}
				}
				return report
			}
			report := makeReport()
			original := makeReport()

			// Each prefix is a case, including the empty stream. Four records
			// allow dissent, an interleaved sibling and a later repeat.
			var visit func([]Classification)
			visit = func(stream []Classification) {
				evidence := make(map[Key]map[string]bool)
				for _, record := range stream {
					if evidence[record.Key] == nil {
						evidence[record.Key] = make(map[string]bool)
					}
					evidence[record.Key][record.Label] = true
				}
				// Count all distinct values, including empty and unsupported ones.
				want := make(map[Key]string)
				for key, set := range evidence {
					if len(set) == 1 {
						for _, label := range []string{"flaky", "non_flaky"} {
							if set[label] {
								want[key] = label
							}
						}
					}
				}
				records := slices.Clone(stream)
				got := ResolveClassifications(records)
				if !slices.Equal(records, stream) || !maps.Equal(got, want) {
					t.Fatalf("stream %v: records after resolution %v, got %v, want %v", stream, records, got, want)
				}

				var join LabelJoin
				for _, key := range []Key{first, retry} {
					observed := slices.Contains(tc.observed, key)
					_, resolved := want[key]
					switch {
					case observed && resolved:
						join.Matched++
					case observed:
						join.ObservationOnly++
					case resolved:
						join.LabelOnly++
					}
				}
				if counts := ReconcileLabels(report, got); counts != join {
					t.Fatalf("stream %v: got %+v, want %+v", stream, counts, join)
				}
				if !maps.Equal(got, want) || !reflect.DeepEqual(report, original) {
					t.Fatalf("stream %v: reconciliation mutated its inputs", stream)
				}

				if len(stream) == 4 {
					return
				}
				for _, key := range []Key{first, retry} {
					for _, label := range []string{"flaky", "non_flaky", "", "unsupported"} {
						visit(append(stream, Classification{Key: key, Label: label}))
					}
				}
			}
			visit(nil)
		})
	}
}
