// Offline acceptance oracle only. No runtime, billing, or savings claim.
// Run from services/selection: go test -v -count=1 ./wastesharedsetup -run '^TestSharedSetup$'
//
// Each measurement is a separate sequential phase in seconds. Attribution
// follows setup consumers, not interval overlap (#274) or nested timers (#583).
package wastesharedsetup

import "testing"

func TestSharedSetup(t *testing.T) {
	type phase struct {
		seconds             int
		unrelated, affected bool // which tests consume this phase
	}
	type account struct {
		total, unrelated, affected, shared int
	}

	tests := []phase{
		{seconds: 3, unrelated: true},
		{seconds: 5, affected: true},
	}
	for _, tc := range []struct {
		name  string
		setup phase
		want  account
	}{
		{
			name:  "one setup for both tests",
			setup: phase{seconds: 12, unrelated: true, affected: true},
			want:  account{total: 20, unrelated: 3, affected: 5, shared: 12},
		},
		{
			name:  "separately timed setup exclusive to unrelated test",
			setup: phase{seconds: 7, unrelated: true},
			want:  account{total: 15, unrelated: 10, affected: 5, shared: 0},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got account
			for _, p := range append([]phase{tc.setup}, tests...) {
				got.total += p.seconds
				switch {
				case p.unrelated && p.affected:
					got.shared += p.seconds
				case p.unrelated:
					got.unrelated += p.seconds
				case p.affected:
					got.affected += p.seconds
				default:
					t.Fatalf("phase has no consumer: %+v", p)
				}
			}
			if got != tc.want {
				t.Errorf("seconds: got %+v, want %+v", got, tc.want)
			}
		})
	}
}
