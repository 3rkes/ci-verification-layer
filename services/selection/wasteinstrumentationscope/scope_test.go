// Offline acceptance oracle only. No runtime behavior or product claim.
// From services/selection:
// go test -count=1 -v ./wasteinstrumentationscope -run '^TestInstrumentationScope$'
package wasteinstrumentationscope_test

import (
	"testing"
	"time"
)

func TestInstrumentationScope(t *testing.T) {
	const changed = "src/price.go"
	type key struct{ revision, version string }
	scope := key{"rev-a", "coverage-v1"}
	type observation struct {
		hits     map[string]bool
		duration time.Duration
	}
	// The record is always present. Only the manifest entry varies.
	records := map[key]observation{
		scope: {hits: map[string]bool{}, duration: 730 * time.Millisecond},
	}
	type manifest map[string]string
	measure := func(m manifest) (bool, time.Duration) {
		record, present := records[scope]
		status, listed := m[changed]
		return present && listed && status == "instrumented" && !record.hits[changed], record.duration
	}

	for _, tc := range []struct {
		name                    string
		input                   manifest
		wantMeasuredNoncoverage bool
	}{
		{"instrumented", manifest{changed: "instrumented"}, true},
		{"explicitly excluded", manifest{changed: "excluded"}, false},
		{"absent from manifest", manifest{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			measured, elapsed := measure(tc.input)
			if measured != tc.wantMeasuredNoncoverage || elapsed != 730*time.Millisecond {
				t.Errorf("got measured noncoverage=%t duration=%v, want %t and 730ms", measured, elapsed, tc.wantMeasuredNoncoverage)
			}
		})
	}
}
