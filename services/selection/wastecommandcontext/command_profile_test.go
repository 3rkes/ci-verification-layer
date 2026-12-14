package wastecommandcontext

import "testing"

type commandProfile struct {
	testID, revision, command string
}

type attempt struct {
	profile        commandProfile
	passed, cached bool
	seconds        int
}

// The first occurrence is the original failure in this fictional run.
func observedAndAttributed(attempts []attempt, classifiedFlaky bool) (observed, attributed int) {
	failure := attempts[0]
	for _, row := range attempts {
		if row.cached {
			continue
		}
		observed += row.seconds
		if row.passed && row.profile == failure.profile && classifiedFlaky {
			attributed = failure.seconds
		}
	}
	return observed, attributed
}

func TestEquivalentRetryCommandProfile(t *testing.T) {
	on := commandProfile{"TestLantern", "fictional-revision", "go test -cover ./lantern"}
	off := on
	off.command = "go test ./lantern"
	attempts := []attempt{
		{profile: on, seconds: 17},
		{profile: off, passed: true, seconds: 23},
		{profile: on, passed: true, cached: true, seconds: 31},
		{profile: on, passed: true, seconds: 19},
	}
	for _, tc := range []struct {
		name                 string
		count                int
		classifiedFlaky      bool
		observed, attributed int
	}{
		{"different_command", 2, true, 40, 0},
		{"cached_matching_command", 3, true, 40, 0},
		{"matching_retry_without_classification", 4, false, 59, 0},
		{"matching_retry_with_classification", 4, true, 59, 17},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gotObserved, gotAttributed := observedAndAttributed(attempts[:tc.count], tc.classifiedFlaky)
			if gotObserved != tc.observed || gotAttributed != tc.attributed {
				t.Fatalf("observed/attributed seconds = %d/%d, want %d/%d", gotObserved, gotAttributed, tc.observed, tc.attributed)
			}
		})
	}
}
