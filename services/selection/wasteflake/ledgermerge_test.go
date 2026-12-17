package wasteflake

import (
	"maps"
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestMergeLedgers(t *testing.T) {
	ms := int64(3)
	a := Observation{Key: Key{"repo", "head", "go", "run", "job", "case", 1}, Result: "failed", DurationMS: &ms, Coverage: []string{"file"}}
	b := a
	b.Result = "passed"
	retry := b
	retry.TestAttempt++
	missing := a
	missing.TestID = ""
	none, empty := a, a
	none.Coverage, empty.Coverage = nil, []string{}
	max := int64(math.MaxInt64)
	large := a
	large.DurationMS = &max
	for _, tc := range []struct {
		name    string
		batches [][]Observation
	}{
		{"empty", nil},
		{"empty_page", [][]Observation{nil, {a}}},
		{"identical_across_pages", [][]Observation{{a, a}, {a, a, a}}},
		{"A_B_A", [][]Observation{{a}, {b}, {a}}},
		{"conflicted_page_repeats", [][]Observation{{a, b, a}, {b, b}}},
		{"missing_identities", [][]Observation{{missing, a}, {missing, b, missing}}},
		{"nil_vs_empty_coverage", [][]Observation{{none}, {empty}}},
		{"split_retry", [][]Observation{{a}, {retry}}},
		{"overflow_removed_by_conflict", [][]Observation{{large, retry}, {a}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			batches := slices.Clone(tc.batches)
			for range 2 {
				final := map[Key]string{a.Key: "flaky", retry.Key: "flaky"}
				labels := maps.Clone(final)
				var pages, before []Report
				var all []Observation
				for _, batch := range batches {
					var initial map[Key]string
					if tc.name == "overflow_removed_by_conflict" {
						initial = labels
					}
					page := Attribute(batch, initial)
					if len(batch) == 2 && tc.name == "overflow_removed_by_conflict" && (!page.Incomplete || page.KnownFlakyMS != nil) {
						t.Fatal("expected page overflow")
					}
					pages = append(pages, page)
					before = append(before, Attribute(batch, initial))
					all = append(all, batch...)
				}
				want := Attribute(all, labels)
				got := MergeLedgers(pages, final)
				if !reflect.DeepEqual(pages, before) || !maps.Equal(final, labels) {
					t.Fatal("merge changed inputs")
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatal("merge differs from single attribution")
				}
				for _, page := range pages {
					alterMergeEvidence(page.MissingIdentity)
					for _, entry := range page.Entries {
						alterMergeEvidence(entry.Observations)
						entry.Redeliveries++
					}
					clear(page.Entries)
					if page.KnownFlakyMS != nil {
						*page.KnownFlakyMS = 0
					}
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatal("merge retained mutable page data")
				}
				// Compare each order with its own first-seen variant order.
				slices.Reverse(batches)
			}
		})
	}
}

func alterMergeEvidence(rows []Observation) {
	for i, row := range rows {
		if row.DurationMS != nil {
			*row.DurationMS = 0
		}
		if len(row.Coverage) > 0 {
			row.Coverage[0] = "changed"
		}
		rows[i] = Observation{}
	}
}
