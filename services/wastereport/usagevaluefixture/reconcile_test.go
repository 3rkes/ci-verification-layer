package usagevaluefixture

import (
	"reflect"
	"testing"
)

// Synthetic interval endpoints are fixture metadata only. Billed quantities
// are supplied independently of the execution windows.
func TestOverlappingAttempts(t *testing.T) {
	first := Usage{Attempt{"run-A", "build", 1}, "3/2", "fake-v1"}
	second := Usage{Attempt{"run-A", "test", 1}, "2", "fake-v2"}
	retry := Usage{Attempt{"run-A", "build", 2}, "1/2", "fake-v2"}
	events := []struct {
		start, end int
		usage      Usage
	}{
		{0, 10, first}, {4, 18, second}, {11, 16, retry}, {0, 10, first},
	}
	var rows []Usage
	for _, e := range events {
		rows = append(rows, e.usage)
	}
	v1, v2 := Amount{"AAA", "1/3"}, Amount{"AAA", "0.2"}
	rates := map[string]Amount{"fake-v1": v1, "fake-v2": v2}
	want := []Contribution{{first, v1, "1/2"}, {second, v2, "2/5"}, {retry, v2, "1/10"}}
	for _, tc := range []struct{ comparison, delta string }{{"1.25", "1/4"}, {"1", "0"}, {"3/4", "-1/4"}} {
		got, err := Reconcile(rows, rates, Amount{"AAA", tc.comparison})
		if err != nil || got.Currency != "AAA" || got.Total != "1" || got.Delta != tc.delta || !reflect.DeepEqual(got.Contributions, want) {
			t.Fatalf("comparison %s: got %+v, error %v", tc.comparison, got, err)
		}
	}
}

func TestUnverified(t *testing.T) {
	row := Usage{Attempt{"run", "job", 1}, "2", "fake-v1"}
	valid := Amount{"AAA", "4"}
	for _, tc := range []struct {
		name   string
		change func(*Usage, *Amount, *Amount)
	}{
		{"missing rate", func(u *Usage, r, c *Amount) { u.RateRevision = "absent" }},
		{"cross currency", func(u *Usage, r, c *Amount) { r.Currency = "BBB" }},
		{"missing quantity", func(u *Usage, r, c *Amount) { u.BilledQuantity = "" }},
		{"missing attempt", func(u *Usage, r, c *Amount) { u.Number = 0 }},
		{"missing comparison", func(u *Usage, r, c *Amount) { c.Value = "" }},
		{"invalid rate", func(u *Usage, r, c *Amount) { r.Value = "1/0" }},
		{"conflict", func(u *Usage, r, c *Amount) { u.Attempt = row.Attempt; u.BilledQuantity = "3" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			extra, rate, comparison := row, valid, valid
			extra.Number = 2
			extra.RateRevision = "fake-v2"
			tc.change(&extra, &rate, &comparison)
			got, err := Reconcile([]Usage{row, extra}, map[string]Amount{"fake-v1": valid, "fake-v2": rate}, comparison)
			if err == nil || !reflect.DeepEqual(got, Result{}) {
				t.Fatalf("got %+v, error %v", got, err)
			}
		})
	}
}
