// Command wasteattestationlag renders two offline, synthetic acceptance controls.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

type roster struct {
	confirmed bool
	attempts  []string
}

type report struct {
	Invocation string `json:"synthetic_invocation"`
	Generation string `json:"output_generation"`
	Capture    string `json:"capture_evidence"`
	Roster     string `json:"independent_roster"`
	Captured   int    `json:"captured_attempts"`
	Subtotal   int    `json:"captured_runner_seconds"`
	Full       *int   `json:"full_observed_runner_seconds"`
}

func evaluate(id string, expected roster, captured map[string]int) report {
	r := report{Invocation: id, Generation: "completed", Capture: "partial", Roster: "partial", Captured: len(captured)}
	for _, seconds := range captured {
		r.Subtotal += seconds
	}
	if !expected.confirmed {
		return r
	}
	r.Roster = "confirmed complete"
	seen := make(map[string]bool)
	for _, attempt := range expected.attempts {
		if _, ok := captured[attempt]; !ok || seen[attempt] {
			return r
		}
		seen[attempt] = true
	}
	if len(seen) == len(captured) {
		r.Capture = "complete"
		full := r.Subtotal
		r.Full = &full
	}
	return r
}

func controls() []report {
	captured := map[string]int{"build/1": 12, "test/1": 18}
	return []report{
		evaluate("partial-roster", roster{attempts: []string{"build/1"}}, captured),
		evaluate("confirmed-roster", roster{confirmed: true, attempts: []string{"build/1", "test/1"}}, captured),
	}
}

func render(w io.Writer, format string, reports []report) error {
	switch format {
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(reports)
	case "markdown":
		for i, r := range reports {
			full := "unknown"
			if r.Full != nil {
				full = fmt.Sprintf("%d runner-seconds", *r.Full)
			}
			if i > 0 {
				if _, err := fmt.Fprintln(w); err != nil {
					return err
				}
			}
			if _, err := fmt.Fprintf(w, "## Synthetic invocation %s\n\n- Output generation: %s\n- Independent roster: %s\n- Capture evidence: %s\n- Captured subtotal: %d runner-seconds across %d attempts\n- Full observed amount: %s\n", r.Invocation, r.Generation, r.Roster, r.Capture, r.Subtotal, r.Captured, full); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("unknown format %q (use markdown or json)", format)
	}
}

func main() {
	format := flag.String("format", "markdown", "markdown or json")
	flag.Parse()
	if err := render(os.Stdout, *format, controls()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
