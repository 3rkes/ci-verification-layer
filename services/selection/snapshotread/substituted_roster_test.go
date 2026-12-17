package snapshotread

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/coverageinput"
)

func TestSnapshotRejectsEqualSizeSubstitution(t *testing.T) {
	for _, tc := range []struct {
		name string
		ids  [3]string
	}{
		{"exact", [3]string{"B", "D", "F"}},
		{"first", [3]string{"A", "D", "F"}},
		{"middle_measured_empty", [3]string{"B", "C", "F"}},
		{"last", [3]string{"B", "D", "G"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want, fixture := fixtures()
			want.Tests = []string{"B", "D", "F"}
			fixture.Evidence.Tests = []coverageinput.Test{
				{ID: tc.ids[0], Coverage: []string{"src/b.go"}},
				{ID: tc.ids[1], Coverage: []string{}},
				{ID: tc.ids[2], Coverage: []string{"src/f.go", "src/shared.go"}},
			}

			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			got := Read(ctx, want, ready(fixture))
			if tc.name != "exact" {
				if got.Reason != Invalid || !got.FullSuite() || got.Evidence != nil {
					t.Fatalf("substituted roster %v should return Invalid and no evidence, got %+v", tc.ids, got)
				}
				return
			}

			if got.Reason != "" || got.FullSuite() || got.Evidence == nil {
				t.Fatalf("exact roster should return evidence, got %+v", got)
			}
			// DeepEqual distinguishes measured-empty coverage from a nil slice.
			expected := []coverageinput.Test{
				{ID: "B", Coverage: []string{"src/b.go"}},
				{ID: "D", Coverage: []string{}},
				{ID: "F", Coverage: []string{"src/f.go", "src/shared.go"}},
			}
			if !reflect.DeepEqual(got.Evidence.Tests, expected) {
				t.Fatalf("got %#v, want %#v", got.Evidence.Tests, expected)
			}
		})
	}
}
