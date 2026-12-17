package wasteflake

import (
	"maps"
	"testing"
)

func TestResolveClassifications(t *testing.T) {
	first := Key{"example/widgets", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "pytest", "run-11", "attempt-1", "test_login", 1}
	retry := first
	retry.TestAttempt = 2

	for _, tc := range []struct {
		name   string
		labels []string
	}{
		{"dissent_first", []string{"non_flaky", "flaky", "flaky"}},
		{"dissent_middle", []string{"flaky", "non_flaky", "flaky"}},
		{"dissent_last", []string{"flaky", "flaky", "non_flaky"}},
		{"unknown_first", []string{"unknown", "flaky"}},
		{"unknown_last", []string{"flaky", "unknown"}},
		{"empty_label", []string{"", "non_flaky"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			records := []Classification{{retry, "flaky"}, {retry, "flaky"}}
			for _, label := range tc.labels {
				records = append(records, Classification{first, label})
			}
			got := ResolveClassifications(records)
			if !maps.Equal(got, map[Key]string{retry: "flaky"}) {
				t.Fatalf("expected only the retry, got %v", got)
			}
			nine, four := int64(9), int64(4)
			report := Attribute([]Observation{
				{Key: first, Result: "failed", DurationMS: &nine},
				{Key: retry, Result: "passed", DurationMS: &four},
			}, got)
			if !report.Incomplete || report.KnownFlakyMS == nil || *report.KnownFlakyMS != 4 {
				t.Fatalf("expected incomplete report with 4 ms, got %+v", report)
			}
		})
	}

	t.Run("unanimous", func(t *testing.T) {
		got := ResolveClassifications([]Classification{
			{first, "non_flaky"}, {retry, "flaky"}, {first, "non_flaky"}, {retry, "flaky"},
		})
		if !maps.Equal(got, map[Key]string{first: "non_flaky", retry: "flaky"}) {
			t.Fatalf("unexpected labels %v", got)
		}
	})

	t.Run("incomplete_keys", func(t *testing.T) {
		for i := range 6 {
			k := first
			fields := []*string{&k.Repo, &k.HeadSHA, &k.Runner, &k.RunID, &k.RunAttemptID, &k.TestID}
			*fields[i] = ""
			if got := ResolveClassifications([]Classification{{k, "flaky"}}); len(got) != 0 {
				t.Errorf("accepted incomplete key %+v", k)
			}
		}
		for _, attempt := range []int{0, -1} {
			k := first
			k.TestAttempt = attempt
			if got := ResolveClassifications([]Classification{{k, "flaky"}}); len(got) != 0 {
				t.Errorf("accepted attempt %d", attempt)
			}
		}
	})
}
