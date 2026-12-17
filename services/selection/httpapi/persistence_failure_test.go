package httpapi

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

func TestPersistenceFailure1376(t *testing.T) {
	body := fixture(t, "request")
	subset := positive(t)
	id := reasonevidence.DecisionID(subset.DecisionID)
	skip := subset.Skipped[0]
	testID := reasonevidence.TestID(skip.TestID)
	candidate := reasonevidence.Reason{Rule: skip.Reason.Rule, Score: skip.Reason.Score}
	score := 0.125
	original := reasonevidence.Reason{Rule: reasonevidence.ModelScore, Score: &score}

	for _, tc := range []struct {
		name     string
		prior    *reasonevidence.Reason
		conflict bool
	}{
		{"normal_save", nil, false},
		{"identical_retry", &candidate, false},
		{"conflicting_retry", &original, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var store reasonevidence.Memory
			if tc.prior != nil {
				if err := store.Save(id, []reasonevidence.TestID{testID}, map[reasonevidence.TestID]reasonevidence.Reason{testID: *tc.prior}); err != nil {
					t.Fatal(err)
				}
			}

			saved := make(chan error, 1)
			h := NewHandler(func(context.Context, Request) (Decision, *float64, error) {
				cutoff := 0.8
				err := store.Save(id, []reasonevidence.TestID{testID}, map[reasonevidence.TestID]reasonevidence.Reason{testID: candidate})
				saved <- err
				return subset, &cutoff, err
			})
			code, got := call(t, h.(handler), context.Background(), body)
			if code != http.StatusOK {
				t.Fatalf("HTTP status = %d", code)
			}
			var saveErr error
			select {
			case saveErr = <-saved:
			default:
				t.Fatal("handler returned without a save result")
			}
			want := candidate
			if tc.conflict {
				if !errors.Is(saveErr, reasonevidence.ErrFullSuite) {
					t.Fatalf("expected conflicting save, got %v", saveErr)
				}
				expectFull(t, got, subset.Binding, "error")
				if got.DecisionID == subset.DecisionID {
					t.Fatal("fallback reused the conflicting decision ID")
				}
				want = original
			} else if saveErr != nil || !reflect.DeepEqual(got, subset) {
				t.Fatalf("save = %v, expected unchanged subset, got %+v", saveErr, got)
			}
			stored, err := store.Lookup(id, testID)
			if err != nil || !reflect.DeepEqual(stored, want) {
				t.Fatalf("stored reason = %+v, %v, want %+v", stored, err, want)
			}
		})
	}
}
