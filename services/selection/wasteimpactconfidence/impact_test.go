package wasteimpactconfidence

import "testing"

type observation struct {
	run, test string
	seconds   int
}

type inference struct {
	run, test, version, impact string
}

type result struct {
	observed           observation
	unknown, unrelated int
}

func attribute(work observation, evidence inference) result {
	r := result{observed: work}
	if evidence.run == work.run && evidence.test == work.test && evidence.version == "impact/v1" && evidence.impact == "unrelated" {
		r.unrelated = work.seconds
	} else {
		r.unknown = work.seconds
	}
	return r
}

func TestImpactEvidenceVersion(t *testing.T) {
	work := observation{run: "run-A", test: "test-A", seconds: 37}
	for _, tc := range []struct {
		name, version      string
		unknown, unrelated int
	}{
		{"missing_marker", "", 37, 0},
		{"bound_control", "impact/v1", 0, 37},
	} {
		t.Run(tc.name, func(t *testing.T) {
			evidence := inference{run: "run-A", test: "test-A", version: tc.version, impact: "unrelated"}
			got := attribute(work, evidence)
			want := result{observed: observation{"run-A", "test-A", 37}, unknown: tc.unknown, unrelated: tc.unrelated}
			if got != want {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}
