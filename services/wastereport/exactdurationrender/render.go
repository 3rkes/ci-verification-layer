// Package exactdurationrender renders local, already-normalized job evidence.
package exactdurationrender

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"time"
)

type Job struct {
	IsRetry *bool  `json:"is_retry"`
	Seconds *int64 `json:"seconds"`
	Priced  bool   `json:"priced"`
}

// Scope identifies the local report subject. Window is [start, end) in UTC.
type Scope struct {
	Repo   string   `json:"repo"`
	Window []string `json:"window"`
}

type Projection struct {
	Scope
	RetryBasis    string `json:"retry_basis"`
	ObservedRetry *int64 `json:"observed_retry_seconds"`
	Complete      bool   `json:"complete"`
	Jobs          []Job  `json:"jobs"`
}

type reportScope struct {
	Repo  string `json:"repo"`
	Start string `json:"start_inclusive_utc"`
	End   string `json:"end_exclusive_utc"`
}

type report struct {
	Scope        *reportScope `json:"scope"`
	Retry        *int64       `json:"observed_retry_seconds"`
	Cohort       string       `json:"cohort"`
	ObservedRows int          `json:"observed_rows"`
	FullRows     *int         `json:"full_cohort_total"`
	Observed     *int64       `json:"observed_seconds"`
	Full         *int64       `json:"full_duration_seconds"`
	Billing      *string      `json:"actual_billing"`
	Timed        string       `json:"timed_among_observed_rows"`
	Priced       string       `json:"priced_among_observed_rows"`
}

type Views struct{ Text, JSON string }

func coverage(count, rows int, complete bool) string {
	if rows > 0 {
		return fmt.Sprintf("%d/%d", count, rows)
	}
	if complete {
		return "not applicable"
	}
	return "unknown"
}

func display[T int | int64](n *T) string {
	if n == nil {
		return "unknown"
	}
	return strconv.FormatInt(int64(*n), 10)
}

// Render produces both views of one projection. Each job represents one distinct execution.
func Render(p Projection) (Views, error) {
	return RenderScoped(p, Scope{})
}

// RenderScoped binds the supplied projection to the independently expected subject.
func RenderScoped(p Projection, expected Scope) (Views, error) {
	if p.Jobs == nil {
		return Views{}, errors.New("jobs must be an array")
	}
	n := len(p.Jobs)
	timed, priced := 0, 0
	var seconds int64
	for _, j := range p.Jobs {
		if j.Seconds == nil {
			continue
		}
		s := *j.Seconds
		if s < 0 || s > math.MaxInt64-seconds {
			return Views{}, errors.New("invalid duration or subtotal overflow")
		}
		seconds += s
		timed++
		if j.Priced {
			priced++
		}
	}
	r := report{Cohort: "partial", ObservedRows: n, Timed: coverage(timed, n, p.Complete), Priced: coverage(priced, n, p.Complete)}
	if p.Complete {
		r.Cohort = "complete"
		r.FullRows = &n
		if timed == n {
			r.Full = &seconds
		}
	}
	if n == 0 {
		if p.Complete {
			r.Cohort = "verified empty"
		} else {
			r.Cohort = "partial empty"
		}
	}
	if timed > 0 || (p.Complete && n == 0) {
		r.Observed = &seconds
	}
	r.Scope = bindScope(p.Scope, expected)
	if r.Scope != nil && p.RetryBasis == "verified_execution_roster" && p.ObservedRetry != nil && r.Observed != nil {
		var retry int64
		allClassified := true
		for _, j := range p.Jobs {
			if j.IsRetry == nil {
				allClassified = false
				break
			}
			if *j.IsRetry && j.Seconds != nil {
				retry += *j.Seconds
			}
		}
		if allClassified && retry == *p.ObservedRetry {
			r.Retry = &retry
		}
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return Views{}, err
	}
	text := fmt.Sprintf("Cohort: %s\nObserved rows: %d\nFull cohort total: %s\nObserved seconds: %s\nFull duration (seconds): %s\nActual billing: unknown\nTimed among observed rows: %s\nPriced among observed rows: %s\n", r.Cohort, n, display(r.FullRows), display(r.Observed), display(r.Full), r.Timed, r.Priced)
	repo, start, end := "unknown", "unknown", "unknown"
	if r.Scope != nil {
		repo, start, end = r.Scope.Repo, r.Scope.Start, r.Scope.End
	}
	text += fmt.Sprintf("Repository: %s\nWindow start (UTC, inclusive): %s\nWindow end (UTC, exclusive): %s\nObserved retry seconds: %s\n", repo, start, end, display(r.Retry))
	return Views{text, string(b) + "\n"}, nil
}

var repoID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

func bindScope(actual, expected Scope) *reportScope {
	if !repoID.MatchString(expected.Repo) || actual.Repo != expected.Repo || len(actual.Window) != 2 || !slices.Equal(actual.Window, expected.Window) {
		return nil
	}
	var endpoints [2]time.Time
	for i, raw := range actual.Window {
		t, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil || t.UTC().Format(time.RFC3339Nano) != raw {
			return nil
		}
		endpoints[i] = t
	}
	if !endpoints[0].Before(endpoints[1]) {
		return nil
	}
	return &reportScope{expected.Repo, expected.Window[0], expected.Window[1]}
}
