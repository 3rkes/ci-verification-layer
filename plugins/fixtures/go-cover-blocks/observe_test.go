package blocks

import (
	"reflect"
	"testing"
)

func TestIsolatedBlockHits(t *testing.T) {
	const header = "mode: set\n"
	const right = "fixture/right.go:1.1,2.2 1 1\n"
	const left = "fixture/left.go:3.1,3.5 2 1\n"
	const zero = "fixture/left.go:4.1,5.1 1 0\n"
	for _, tc := range []struct {
		name, profile      string
		isolated, complete bool
		state              string
		hits               []string
	}{
		{"multiple_and_repeated", header + right + zero + left + left + zero, true, true, "measured", []string{"f01", "f02"}},
		{"zero_file_excluded", header + zero + right, true, true, "measured", []string{"f02"}},
		{"all_zero", header + zero, true, true, "measured", []string{}},
		{"header_only", header, true, true, "no-blocks", nil},
		{"malformed_final", header + right + "fixture/left.go:1.2,3.4 1", true, true, "malformed", nil},
		{"invalid_count", header + right + "fixture/left.go:1.2,3.4 1 2", true, true, "malformed", nil},
		{"reversed", header + right + "fixture/left.go:2.3,2.1 1 1", true, true, "malformed", nil},
		{"unknown_file", header + right + "fixture/other.go:1.2,3.4 1 0", true, true, "unknown-file", nil},
		{"incomplete", header + right, true, false, "incomplete", nil},
		{"incomplete_zero", header + zero, true, false, "incomplete", nil},
		{"package_aggregate", header + right + left, false, true, "not-isolated", nil},
		{"wrong_mode", "mode: count\n" + right, true, true, "invalid-mode", nil},
		{"second_profile", header + right + header + left, true, true, "malformed", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, exit := range []int{0, 17} {
				got := observe(tc.profile, tc.isolated, tc.complete, exit)
				if got.ExitStatus != exit || got.State != tc.state || !reflect.DeepEqual(got.Hits, tc.hits) {
					t.Errorf("unexpected summary for exit %d", exit)
				}
			}
		})
	}
}
