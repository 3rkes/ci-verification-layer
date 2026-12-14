package diagnosticfixture

import "testing"

func TestSyntheticProjection(t *testing.T) {
	// Literal producer bytes keep this check independent of the enum declarations.
	fixtures := []struct {
		name   string
		status Status
		reason Reason
		want   string
	}{
		{"validated selection", 1, 1, "{\"status\":\"selected\",\"reason\":\"validated\"}\n"},
		{"incomplete diff", 2, 2, "{\"status\":\"full_suite\",\"reason\":\"incomplete_diff\"}\n"},
		{"low confidence", 2, 3, "{\"status\":\"full_suite\",\"reason\":\"low_confidence\"}\n"},
	}
	for _, f := range fixtures {
		t.Run(f.name, func(t *testing.T) {
			for range 2 {
				if got := Project(f.status, f.reason); got != f.want {
					t.Fatalf("got %q, want %q", got, f.want)
				}
			}
		})
	}
}

func TestAllOtherPairsAreAnonymousUnknown(t *testing.T) {
	const want = "{\"status\":\"unknown\",\"reason\":\"unknown\"}\n"
	for status := 0; status < 256; status++ {
		for reason := 0; reason < 256; reason++ {
			switch [2]int{status, reason} {
			case [2]int{1, 1}, [2]int{2, 2}, [2]int{2, 3}:
				continue
			}
			if got := Project(Status(status), Reason(reason)); got != want {
				t.Fatalf("status=%d reason=%d: got %q, want %q", status, reason, got, want)
			}
		}
	}
}
