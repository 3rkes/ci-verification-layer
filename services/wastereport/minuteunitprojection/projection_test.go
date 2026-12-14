package minuteunitprojection

import "testing"

func seconds(n uint64) *uint64 { return &n }

func syntheticUnits(n uint64) uint64 {
	units := n / 60
	if n%60 != 0 {
		units++
	}
	return units
}

func TestProjection(t *testing.T) {
	if syntheticUnits(61) != 2 || syntheticUnits(2) != 1 {
		t.Fatal("synthetic fixtures must model 2 and 1 units independently")
	}
	for _, tc := range []struct {
		name     string
		attempts []*uint64
		model    func(uint64) uint64
		seconds  string
		minutes  string
		units    string // empty when unavailable
		unknown  int
	}{
		{"Exact61Plus2", []*uint64{seconds(61), seconds(2)}, syntheticUnits, "63", "1.05", "3", 0},
		{"Zero", []*uint64{seconds(0)}, syntheticUnits, "0", "0", "0", 0},
		{"Mixed", []*uint64{seconds(2), nil, seconds(0)}, syntheticUnits, "2", "1/30", "", 1},
		{"Unknown", []*uint64{nil}, syntheticUnits, "0", "0", "", 1},
		{"Retry", []*uint64{seconds(60), seconds(60)}, syntheticUnits, "120", "2", "2", 0},
		{"NoModel", []*uint64{seconds(61), seconds(2)}, nil, "63", "1.05", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Project(tc.attempts, tc.model)
			var units string
			if got.ModeledUnits != nil {
				units = got.ModeledUnits.String()
			}
			if got.KnownSeconds.String() != tc.seconds || got.KnownMinutes != tc.minutes ||
				units != tc.units || got.UnknownAttempts != tc.unknown || got.Complete() != (tc.unknown == 0) {
				t.Fatalf("unexpected projection: %+v", got)
			}
		})
	}
}
