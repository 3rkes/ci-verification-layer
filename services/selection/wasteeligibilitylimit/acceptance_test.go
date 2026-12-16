// From services/selection: go test -count=1 -v ./wasteeligibilitylimit -run '^TestEligibilityLimit$'
package wasteeligibilitylimit_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

func TestEligibilityLimit(t *testing.T) {
	measured := func(id string, ms int64) wasteflake.Observation {
		return wasteflake.Observation{
			Key: wasteflake.Key{
				Repo: "fixture/limit", HeadSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
				Runner: "go", RunID: "1", RunAttemptID: "1", TestID: id, TestAttempt: 1,
			},
			Result: "passed", ObservedAt: "2026-01-01T00:00:00Z", DurationMS: &ms,
		}
	}
	large := measured("large", math.MaxInt64-10)
	ten := measured("ten", 10)
	extra := measured("extra", 11)
	deliveries := []wasteflake.Observation{large, ten, extra, measured("large", math.MaxInt64-10)}
	wantEntries := map[wasteflake.Key]*wasteflake.Entry{
		large.Key: {Observations: []wasteflake.Observation{measured("large", math.MaxInt64-10)}, Redeliveries: 1},
		ten.Key:   {Observations: []wasteflake.Observation{measured("ten", 10)}},
		extra.Key: {Observations: []wasteflake.Observation{measured("extra", 11)}},
	}

	limit := int64(math.MaxInt64)
	for _, tc := range []struct {
		name, classification string
		incomplete           bool
		total                *int64
	}{
		{"excluded", "non_flaky", false, &limit},
		{"unclassified", "", true, &limit},
		{"overflow", "flaky", true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			classes := map[wasteflake.Key]string{large.Key: "flaky", ten.Key: "flaky"}
			if tc.classification != "" {
				classes[extra.Key] = tc.classification
			}
			order := []int{0, 1, 2, 3}
			var checkOrders func(int)
			checkOrders = func(pos int) {
				if pos < len(order) {
					for i := pos; i < len(order); i++ {
						order[pos], order[i] = order[i], order[pos]
						checkOrders(pos + 1)
						order[pos], order[i] = order[i], order[pos]
					}
					return
				}
				var events []wasteflake.Observation
				for _, i := range order {
					events = append(events, deliveries[i])
				}
				got := wasteflake.Attribute(events, classes)
				if got.Incomplete != tc.incomplete {
					t.Errorf("order %v: incomplete = %t, want %t", order, got.Incomplete, tc.incomplete)
				}
				if (got.KnownFlakyMS == nil) != (tc.total == nil) {
					t.Errorf("order %v: nil subtotal = %t, want %t", order, got.KnownFlakyMS == nil, tc.total == nil)
				} else if tc.total != nil && *got.KnownFlakyMS != *tc.total {
					t.Errorf("order %v: subtotal = %d, want %d", order, *got.KnownFlakyMS, *tc.total)
				}
				if len(got.MissingIdentity) != 0 || !reflect.DeepEqual(got.Entries, wantEntries) {
					t.Errorf("order %v: expected three measured entries and one large redelivery, got %+v", order, got)
				}
			}
			checkOrders(0)
		})
	}
}
