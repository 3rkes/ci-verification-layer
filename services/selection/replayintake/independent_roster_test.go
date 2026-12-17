package replayintake

import "testing"

func TestIndependentReplayRoster(t *testing.T) {
	// Agreement between the two arms cannot supply the expected inventory.
	reference := fixture{
		scope:        scope{"synthetic", "tree-a", "go test", "first"},
		heldOut:      true,
		tests:        roster{true, []string{"TestRead", "TestWrite"}},
		changedPaths: roster{true, []string{"read.go", "write.go"}},
	}
	for _, tc := range []struct {
		name                  string
		leftTests, rightTests []string
		leftPaths, rightPaths []string
		want                  result
	}{
		{
			"matching",
			[]string{"TestRead", "TestWrite"}, []string{"TestRead", "TestWrite"},
			[]string{"read.go", "write.go"}, []string{"read.go", "write.go"},
			eligible,
		},
		{
			"shared_test_omission",
			[]string{"TestRead"}, []string{"TestRead"},
			[]string{"read.go", "write.go"}, []string{"read.go", "write.go"},
			incompleteTests,
		},
		{
			"shared_path_omission",
			[]string{"TestRead", "TestWrite"}, []string{"TestRead", "TestWrite"},
			[]string{"read.go"}, []string{"read.go"},
			incompletePaths,
		},
		{
			"same_size_test_substitution",
			[]string{"TestRead", "TestDelete"}, []string{"TestRead", "TestDelete"},
			[]string{"read.go", "write.go"}, []string{"read.go", "write.go"},
			incompleteTests,
		},
		{
			"same_size_path_substitution",
			[]string{"TestRead", "TestWrite"}, []string{"TestRead", "TestWrite"},
			[]string{"read.go", "delete.go"}, []string{"read.go", "delete.go"},
			incompletePaths,
		},
		{
			"reordered",
			[]string{"TestWrite", "TestRead"}, []string{"TestWrite", "TestRead"},
			[]string{"write.go", "read.go"}, []string{"write.go", "read.go"},
			eligible,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			left := fixture{
				scope:        scope{"synthetic", "tree-a", "go test", "first"},
				heldOut:      true,
				tests:        roster{true, tc.leftTests},
				changedPaths: roster{true, tc.leftPaths},
			}
			right := fixture{
				scope:        scope{"synthetic", "tree-a", "go test", "first"},
				heldOut:      true,
				tests:        roster{true, tc.rightTests},
				changedPaths: roster{true, tc.rightPaths},
			}
			if got := preflight(reference, left); got != tc.want {
				t.Errorf("left arm returned %d, want %d", got, tc.want)
			}
			if got := preflight(reference, right); got != tc.want {
				t.Errorf("right arm returned %d, want %d", got, tc.want)
			}
		})
	}
}
