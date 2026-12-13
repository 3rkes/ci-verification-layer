package configfixture

import "testing"

func TestResolveAlwaysRequestsFullSuite(t *testing.T) {
	for _, tc := range []struct{ name, raw string }{
		{"absent config", ""},
		{"empty object", "{}"},
		{"absent cutoff", `{"mode":"selection"}`},
		{"malformed cutoff", `{"mode":"selection","cutoff":1e}`},
		{"wrong cutoff type", `{"mode":"selection","cutoff":"0.5"}`},
		{"null cutoff", `{"mode":"shadow","cutoff":null}`},
		{"absent mode", `{"cutoff":0.5}`},
		{"unknown mode", `{"mode":"other","cutoff":0.5}`},
		{"full suite", `{"mode":"full-suite","cutoff":0.5}`},
		{"selection requested", `{"mode":"selection","cutoff":0.5}`},
		{"shadow requested", `{"mode":"shadow","cutoff":0.5}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Resolve([]byte(tc.raw))
			if got.Mode != "full-suite" || got.Cutoff != nil || got.ShadowEnabled {
				t.Fatalf("Resolve(%q) = %+v; want full-suite, nil cutoff, shadow disabled", tc.raw, got)
			}
		})
	}
}
