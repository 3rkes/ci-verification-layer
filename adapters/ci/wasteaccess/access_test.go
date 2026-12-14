package wasteaccess

import "testing"

func TestClassify(t *testing.T) {
	zero, one, invalid := 0, 1, -1
	for _, tc := range []struct {
		name     string
		response Response
		want     Diagnostic
	}{
		{"undisclosed", Response{Status: 404}, Undisclosed},
		{"missing read", Response{Status: 403, ActionsReadDenied: true}, MissingRead},
		{"generic forbidden", Response{Status: 403}, Unknown},
		{"ambiguous forbidden", Response{Status: 403, ActionsReadDenied: true, LimitReached: true}, Unknown},
		{"limited forbidden", Response{Status: 403, LimitReached: true}, RateLimited},
		{"limited", Response{Status: 429}, RateLimited},
		{"empty", Response{Status: 200, Complete: true, Runs: &zero}, Empty},
		{"present", Response{Status: 200, Complete: true, Runs: &one}, Present},
		{"omitted count", Response{Status: 200, Complete: true}, Unknown},
		{"negative count", Response{Status: 200, Complete: true, Runs: &invalid}, Unknown},
		{"partial", Response{Status: 200, Runs: &zero}, Unknown},
		{"retry", Response{Status: 503, Complete: true, Runs: &zero}, Unknown},
		{"unexpected status", Response{Status: 204}, Unknown},
		{"conflicting success", Response{Status: 200, Complete: true, Runs: &zero, LimitReached: true}, Unknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := tc.response
			r.RepositoryID = 7
			if got := Classify(7, r, nil); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
			if Classify(8, r, nil) != Unknown || Classify(0, Response{}, nil) != Unknown {
				t.Fatal("accepted unbound response")
			}
		})
	}
}
