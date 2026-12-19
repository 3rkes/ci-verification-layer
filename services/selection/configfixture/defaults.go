// Package configfixture models selector defaults for offline fixture tests.
package configfixture

// Defaults describes the fixture's effective configuration.
// A nil cutoff means no threshold has been chosen.
type Defaults struct {
	Mode          string
	Cutoff        *float64
	ShadowEnabled bool
}

// Resolve ignores the raw configuration because the fixture always requests
// the full suite, even when the input is valid.
func Resolve(_ []byte) Defaults {
	return Defaults{Mode: "full-suite"}
}
