// Package outcomeexport projects local selection outcome counters.
package outcomeexport

import (
	"errors"

	"github.com/3rkes/ci-verification-layer/services/selection/outcome"
)

// Counts contains only aggregate categories observed by the parent counter.
// FullSuite counts timely full-suite decisions. The other fields describe
// observed outcomes, without assuming that a subsequent full run occurred.
type Counts struct {
	FullSuite int `json:"full_suite"`
	Invalid   int `json:"invalid"`
	Timeout   int `json:"timeout"`
	Unknown   int `json:"unknown"`
}

// Project reads one snapshot without consuming it or retaining any state.
func Project(c outcome.Counts) (Counts, error) {
	if c.Received < 0 || c.Terminal < 0 || c.FullSuite < 0 || c.FullSuite > c.Terminal {
		return Counts{}, errors.New("invalid decision counts")
	}
	remaining := c.Received
	for _, n := range [...]int{c.Terminal, c.Invalid, c.Timeout, c.Unknown} {
		if n < 0 || n > remaining {
			return Counts{}, errors.New("invalid outcome counts")
		}
		remaining -= n
	}
	if remaining != 0 {
		return Counts{}, errors.New("unaccounted outcomes")
	}
	return Counts{FullSuite: c.FullSuite, Invalid: c.Invalid, Timeout: c.Timeout, Unknown: c.Unknown}, nil
}
