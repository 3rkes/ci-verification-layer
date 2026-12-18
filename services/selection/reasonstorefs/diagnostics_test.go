package reasonstorefs

import (
	"errors"
	"testing"

	ev "github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

func TestLookupDiagnosticOmitsPrivatePath(t *testing.T) {
	s := openTest(t, t.TempDir())
	got, err := s.Lookup(decision, ids[0])
	if got != (ev.Reason{}) || !errors.Is(err, ev.ErrFullSuite) || err.Error() != "skip evidence unavailable: run full suite: read batch" {
		t.Fatalf("Lookup = %+v, %v; want zero reason and fixed read diagnostic", got, err)
	}
}

func TestSaveDiagnosticOmitsPublisherDetails(t *testing.T) {
	for _, tc := range []struct {
		name   string
		linked bool
	}{
		{"before link", false},
		{"after link", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			s := openTest(t, dir)
			injected := errors.New("synthetic private publisher detail")
			reached := false
			s.checkpoint = func(published bool) error {
				if published == tc.linked {
					reached = true
					return injected
				}
				return nil
			}
			want := fixture(0.25)
			err := s.Save(decision, ids, want)
			if !reached || !errors.Is(err, ev.ErrFullSuite) || err.Error() != "skip evidence unavailable: run full suite: publish batch" || errors.Is(err, injected) {
				t.Fatalf("Save = %v; want fixed publish diagnostic at checkpoint", err)
			}

			reopened := openTest(t, dir)
			if tc.linked {
				check(t, reopened, want)
			} else {
				for _, id := range ids {
					got, err := reopened.Lookup(decision, id)
					if got != (ev.Reason{}) || !errors.Is(err, ev.ErrFullSuite) {
						t.Fatalf("unpublished Lookup(%q) = %+v, %v", id, got, err)
					}
				}
			}
			if err := reopened.Save(decision, ids, want); err != nil {
				t.Fatalf("retry: %v", err)
			}
			full(t, reopened.Save(decision, ids, fixture(0.75)))
			check(t, openTest(t, dir), want)
		})
	}
}
