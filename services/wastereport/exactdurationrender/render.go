// Package exactdurationrender renders local, already-normalized job evidence.
package exactdurationrender

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
)

type Job struct {
	Seconds *int64 `json:"seconds"`
	Priced  bool   `json:"priced"`
}

type Projection struct {
	Complete bool  `json:"complete"`
	Jobs     []Job `json:"jobs"`
}

type report struct {
	Cohort       string  `json:"cohort"`
	ObservedRows int     `json:"observed_rows"`
	FullRows     *int    `json:"full_cohort_total"`
	Observed     *int64  `json:"observed_seconds"`
	Full         *int64  `json:"full_duration_seconds"`
	Billing      *string `json:"actual_billing"`
	Timed        string  `json:"timed_among_observed_rows"`
	Priced       string  `json:"priced_among_observed_rows"`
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
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return Views{}, err
	}
	text := fmt.Sprintf("Cohort: %s\nObserved rows: %d\nFull cohort total: %s\nObserved seconds: %s\nFull duration (seconds): %s\nActual billing: unknown\nTimed among observed rows: %s\nPriced among observed rows: %s\n", r.Cohort, n, display(r.FullRows), display(r.Observed), display(r.Full), r.Timed, r.Priced)
	return Views{text, string(b) + "\n"}, nil
}
