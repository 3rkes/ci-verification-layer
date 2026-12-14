package wastecrossrunnercoverage

import "testing"

type execution struct {
	id, runner, test, source string
}

type sample struct {
	cell    execution
	seconds int
}

type coverage struct {
	cell     execution
	complete bool
	paths    []string
}

type seconds struct {
	observed, unrelated, unknown int
}

// Each candidate belongs to a single observation. Only complete, exact-cell
// evidence can establish that the changed path was outside its coverage.
func attribute(s sample, changed string, candidate coverage) seconds {
	result := seconds{observed: s.seconds, unknown: s.seconds}
	if candidate.cell != s.cell || !candidate.complete || len(candidate.paths) == 0 {
		return result
	}
	for _, path := range candidate.paths {
		if path == changed {
			return result
		}
	}
	return seconds{observed: s.seconds, unrelated: s.seconds}
}

func TestMatrixCellCoverageIsolation(t *testing.T) {
	linux := execution{"job-101", "linux-amd64", "TestParse", "parser_test.go"}
	mac := execution{"job-102", "macos-arm64", linux.test, linux.source}
	proof := coverage{linux, true, []string{"parser.go"}}
	for _, tc := range []struct {
		name      string
		candidate coverage
	}{
		{"missing", coverage{}},
		{"foreign", proof},
		{"same_id_foreign_environment", coverage{execution{mac.id, linux.runner, mac.test, mac.source}, true, proof.paths}},
		{"same_environment_foreign_id", coverage{execution{linux.id, mac.runner, mac.test, mac.source}, true, proof.paths}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := attribute(sample{linux, 12}, "formatter.go", proof)
			b := attribute(sample{mac, 12}, "formatter.go", tc.candidate)
			if a != (seconds{12, 12, 0}) || b != (seconds{12, 0, 12}) {
				t.Fatalf("linux %+v, macOS %+v", a, b)
			}
			total := seconds{a.observed + b.observed, a.unrelated + b.unrelated, a.unknown + b.unknown}
			if total != (seconds{24, 12, 12}) || total.observed != total.unrelated+total.unknown {
				t.Fatalf("combined %+v", total)
			}
		})
	}
}
