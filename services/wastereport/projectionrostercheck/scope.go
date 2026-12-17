package projectionrostercheck

import (
	"errors"
	"strings"
	"time"
)

// Scope identifies a capture over the half-open UTC interval [Start, End).
type Scope struct {
	Repo, Invocation string
	Start, End       time.Time
}

// ErrScope means the capture cannot be attributed to the requested report.
var ErrScope = errors.New("invalid or mismatched projection scope")

// CheckScoped requires unique roster identities and a trusted request independent of the supplied capture.
// Only a nil error permits use of the summary, including a roster mismatch.
func CheckScoped(request, capture Scope, roster []Identity, deliveries []Delivery) (Summary, error) {
	if strings.TrimSpace(request.Repo) == "" || strings.TrimSpace(request.Invocation) == "" ||
		request.Start.IsZero() || request.End.IsZero() ||
		request.Start.Location() != time.UTC || request.End.Location() != time.UTC ||
		request.End.Sub(request.Start) < 30*24*time.Hour || request != capture {
		return Summary{}, ErrScope
	}
	valid := func(id Identity) bool {
		return id.Repo == request.Repo && id.Attempt > 0 &&
			strings.TrimSpace(id.Revision) != "" &&
			strings.TrimSpace(id.Run) != "" &&
			strings.TrimSpace(id.Job) != ""
	}
	seen := make(map[Identity]bool, len(roster))
	for _, id := range roster {
		if !valid(id) || seen[id] {
			return Summary{}, ErrScope
		}
		seen[id] = true
	}
	for _, row := range deliveries {
		if !valid(row.Identity) {
			return Summary{}, ErrScope
		}
	}
	return Check(roster, deliveries), nil
}
