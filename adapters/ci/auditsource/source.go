// Package auditsource validates synthetic Actions history evidence offline.
package auditsource

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

// Scope pins both immutable ID and exact owner/name. Bounds describe
// [StartUTC, EndUTC) in whole-second UTC with a literal Z.
type Scope struct {
	RepositoryID     int64
	FullName         string
	StartUTC, EndUTC string
}

// Fixture is an inert description of a single public Actions read.
// Scope records the repository and interval observed independently.
type Fixture struct {
	Scope             Scope
	Method, Path      string
	Anonymous, Public bool
	Status            int
	Redirected        bool
}

// Receipt attests only to the matching anonymous fixture and allowed route.
// It makes no claim about coverage or authorization to collect history.
type Receipt struct {
	Scope        Scope
	Method, Path string
}

var fullName = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?/[A-Za-z0-9_.-]+$`)

func validInterval(s Scope) bool {
	const layout = "2006-01-02T15:04:05Z"
	start, errStart := time.Parse(layout, s.StartUTC)
	end, errEnd := time.Parse(layout, s.EndUTC)
	// Parse also accepts fractional seconds absent from the layout.
	return errStart == nil && errEnd == nil && start.Year() > 0 &&
		start.Format(layout) == s.StartUTC && end.Format(layout) == s.EndUTC && start.Before(end)
}

// ValidateSource returns a zero receipt on every rejection. Only the
// repository workflow-run listing is admitted, with no query or suffix.
func ValidateSource(scope Scope, fixture Fixture) (Receipt, error) {
	if scope.RepositoryID <= 0 || !fullName.MatchString(scope.FullName) ||
		strings.HasSuffix(scope.FullName, "/.") || strings.HasSuffix(scope.FullName, "/..") || fixture.Scope != scope {
		return Receipt{}, errors.New("invalid or mismatched source scope")
	}
	if !validInterval(scope) {
		return Receipt{}, errors.New("invalid UTC interval")
	}
	if fixture.Method != "GET" || fixture.Path != "/repos/"+scope.FullName+"/actions/runs" {
		return Receipt{}, errors.New("unsupported Actions route")
	}
	if !fixture.Anonymous || !fixture.Public || fixture.Status != 200 || fixture.Redirected {
		return Receipt{}, errors.New("expected direct anonymous public success")
	}
	return Receipt{Scope: scope, Method: fixture.Method, Path: fixture.Path}, nil
}
