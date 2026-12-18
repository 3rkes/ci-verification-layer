// Command unassignedsummary reads one local JSON document from standard input.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
)

type execution struct {
	Repository string `json:"repository"`
	Run        string `json:"run"`
	Attempt    int    `json:"attempt"`
	Job        string `json:"job"`
}

func (a execution) valid() bool {
	return a.Repository != "" && a.Run != "" && a.Attempt > 0 && a.Job != ""
}

type attempt struct {
	execution
	Revision string `json:"tested_revision"`
}

type row struct {
	attempt
	Seconds *int64 `json:"seconds"`
}

// Track presence separately so even null or zero counts as a field.
type singleField[T any] struct {
	seen  bool
	value T
}

func (f *singleField[T]) UnmarshalJSON(data []byte) error {
	if f.seen {
		return errors.New("duplicate field")
	}
	f.seen = true
	return json.Unmarshal(data, &f.value)
}

func (r *row) UnmarshalJSON(data []byte) error {
	// Let encoding/json match escaped and case-insensitive keys itself.
	type plainRow row
	var decoded struct {
		plainRow
		Attempt singleField[int]    `json:"attempt"`
		Seconds singleField[*int64] `json:"seconds"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*r = row(decoded.plainRow)
	r.Attempt = decoded.Attempt.value
	r.Seconds = decoded.Seconds.value
	return nil
}

type input struct {
	Jobs        []row `json:"jobs"`
	Allocations []row `json:"allocations"`
}

func (in *input) UnmarshalJSON(data []byte) error {
	var decoded struct {
		Jobs        singleField[[]row] `json:"jobs"`
		Allocations singleField[[]row] `json:"allocations"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	in.Jobs = decoded.Jobs.value
	in.Allocations = decoded.Allocations.value
	return nil
}

type measuredSeconds struct {
	ObservedSeconds        int64 `json:"observed_seconds"`
	AssignedSeconds        int64 `json:"assigned_seconds"`
	UnassignedSeconds      int64 `json:"unassigned_seconds"`
	UnassignedRetrySeconds int64 `json:"unassigned_retry_seconds"`
}

type summary struct {
	MeasuredSubset *measuredSeconds `json:"measured_subset"`
	TimedJobs      int              `json:"timed_jobs"`
	UntimedJobs    int              `json:"untimed_jobs"`
}

func summarize(in input) (summary, error) {
	var out summary
	// Multiple claims for one attempt cannot establish a single measured amount.
	claims := make(map[attempt]*int64)
	for _, allocation := range in.Allocations {
		if allocation.Revision == "" {
			continue
		}
		if _, exists := claims[allocation.attempt]; exists {
			claims[allocation.attempt] = nil
		} else {
			claims[allocation.attempt] = allocation.Seconds
		}
	}
	seen := make(map[execution]bool)
	for _, job := range in.Jobs {
		if !job.valid() || seen[job.execution] {
			return summary{}, errors.New("missing or duplicate job identity")
		}
		seen[job.execution] = true
		if job.Seconds == nil {
			out.UntimedJobs++
			continue
		}
		if out.MeasuredSubset == nil {
			out.MeasuredSubset = &measuredSeconds{}
		}
		out.TimedJobs++
		measured := out.MeasuredSubset
		duration := *job.Seconds
		if duration < 0 || duration > math.MaxInt64-measured.ObservedSeconds {
			return summary{}, errors.New("invalid observed duration")
		}
		measured.ObservedSeconds += duration
		unassigned := duration
		if amount := claims[job.attempt]; amount != nil && *amount > 0 && *amount <= duration {
			measured.AssignedSeconds += *amount
			unassigned -= *amount
		}
		measured.UnassignedSeconds += unassigned
		if job.Attempt > 1 {
			measured.UnassignedRetrySeconds += unassigned
		}
	}
	return out, nil
}

func report(r io.Reader, w io.Writer) error {
	var in input
	decoder := json.NewDecoder(r)
	if err := decoder.Decode(&in); err != nil || in.Jobs == nil {
		return errors.New("expected a JSON object with a jobs array")
	}
	if decoder.Decode(new(json.RawMessage)) != io.EOF {
		return errors.New("unexpected trailing input")
	}
	out, err := summarize(in)
	if err != nil {
		return err
	}
	return json.NewEncoder(w).Encode(out)
}

func main() {
	if err := report(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
