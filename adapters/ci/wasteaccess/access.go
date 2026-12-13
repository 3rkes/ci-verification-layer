// Package wasteaccess classifies synthetic responses for one Actions history read.
package wasteaccess

type Diagnostic string

const (
	Unknown     Diagnostic = "unknown"
	Undisclosed Diagnostic = "repo_inaccessible_or_undisclosed"
	MissingRead Diagnostic = "missing_actions_read"
	RateLimited Diagnostic = "rate_limited"
	Empty       Diagnostic = "verified_empty"
	Present     Diagnostic = "verified_nonempty"
)

// Response models already-decoded fixture evidence. A nil Runs means omitted.
type Response struct {
	RepositoryID      uint64
	Status            int
	ActionsReadDenied bool
	LimitReached      bool
	Complete          bool
	Runs              *int
}

// Classify returns only a fixed diagnostic. Transport failures invalidate the response.
func Classify(requestedID uint64, r Response, transportErr error) Diagnostic {
	if requestedID == 0 || requestedID != r.RepositoryID || transportErr != nil {
		return Unknown
	}
	switch r.Status {
	case 404:
		return Undisclosed
	case 403:
		if r.LimitReached && r.ActionsReadDenied {
			return Unknown
		}
		if r.LimitReached {
			return RateLimited
		}
		if r.ActionsReadDenied {
			return MissingRead
		}
	case 429:
		return RateLimited
	case 200:
		if !r.Complete || r.Runs == nil || *r.Runs < 0 || r.ActionsReadDenied || r.LimitReached {
			return Unknown
		}
		if *r.Runs == 0 {
			return Empty
		}
		return Present
	}
	return Unknown
}
