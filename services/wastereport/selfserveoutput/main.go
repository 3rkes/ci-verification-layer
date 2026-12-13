package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type window struct {
	From string `json:"from_utc"`
	To   string `json:"to_utc"`
}

type estimate struct {
	Basis    string `json:"basis"`
	Currency string `json:"currency"`
	Coverage string `json:"coverage"`
	Priced   *int   `json:"priced_job_minutes"`
	Cost     *int   `json:"cost_cents"`
}

type report struct {
	Source      string    `json:"source"`
	Case        string    `json:"case"`
	Window      window    `json:"window"`
	History     string    `json:"history_completeness"`
	Reason      *string   `json:"coverage_reason"`
	Minutes     *int      `json:"observed_job_minutes"`
	Billing     *int      `json:"actual_billing"`
	Attribution *string   `json:"waste_attribution"`
	Realized    *int      `json:"realized_savings"`
	Selector    *int      `json:"selector_savings"`
	Model       *estimate `json:"model_estimate,omitempty"`
}

type change struct {
	Minutes *int `json:"ci_minutes"`
	Rate    *int `json:"rate_cents"`
}

func readFixture(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

func build(name string, includeModel bool) (report, error) {
	r := report{Source: "Synthetic GitHub Actions fixture", Case: name,
		Window: window{"2026-11-01T00:00:00Z", "2026-12-01T00:00:00Z"}}
	if includeModel {
		r.Model = &estimate{Basis: "Synthetic per-change rates (fixture v1)", Currency: "USD", Coverage: "unavailable"}
	}
	if name == "created_window_gap" {
		var gap struct {
			window
			Expected struct {
				State  string
				Reason *string
			}
		}
		if err := readFixture("../../../api/history/created-window-gap.json", &gap); err != nil {
			return r, err
		}
		r.Window, r.History, r.Reason = gap.window, gap.Expected.State, gap.Expected.Reason
		return r, nil
	}
	var cases map[string]struct{ Changes []change }
	if err := readFixture("../../../dashboard/testdata/waste-report/cases.json", &cases); err != nil {
		return r, err
	}
	c, ok := cases[name]
	if !ok {
		return r, fmt.Errorf("unknown fixture case %q", name)
	}
	if c.Changes == nil {
		reason := "missing_history"
		r.History, r.Reason = "unavailable", &reason
		return r, nil
	}
	r.History = "complete"
	total, priced, cost := 0, 0, 0
	covered := "complete"
	pricedRows := 0
	for _, row := range c.Changes {
		if row.Minutes == nil || *row.Minutes < 0 {
			return r, fmt.Errorf("invalid fixture job minutes")
		}
		total += *row.Minutes
		if row.Rate == nil {
			covered = "partial"
			continue
		}
		if *row.Rate < 0 {
			return r, fmt.Errorf("invalid fixture rate")
		}
		pricedRows++
		priced += *row.Minutes
		cost += *row.Minutes * *row.Rate
	}
	r.Minutes = &total
	if r.Model != nil {
		r.Model.Coverage, r.Model.Priced = covered, &priced
		if pricedRows > 0 || len(c.Changes) == 0 {
			r.Model.Cost = &cost
		}
	}
	return r, nil
}

func number(value *int) string {
	if value == nil {
		return "unknown"
	}
	return strconv.Itoa(*value)
}

func human(r report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s / %s\nObservation window (UTC): [%s, %s)\nHistory completeness: %s\n", r.Source, r.Case, r.Window.From, r.Window.To, r.History)
	if r.Reason != nil {
		fmt.Fprintf(&b, "Coverage reason: %s\n", *r.Reason)
	}
	fmt.Fprintf(&b, "Observed job minutes: %s\n", number(r.Minutes))
	b.WriteString("Actual billing: unknown\nWaste attribution: unknown\nRealized savings: unknown\nSelector savings: unknown\n")
	if m := r.Model; m != nil {
		fmt.Fprintf(&b, "Model estimate: %s\nRate coverage: %s\nPriced job minutes: %s\nModeled cost (%s cents): %s\n", m.Basis, m.Coverage, number(m.Priced), m.Currency, number(m.Cost))
	}
	return b.String()
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("selfserveoutput", flag.ContinueOnError)
	name := flags.String("case", "complete", "synthetic fixture case")
	format := flags.String("format", "text", "text or json")
	model := flags.Bool("include-model", false, "include synthetic cost estimate")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	r, err := build(*name, *model)
	if err != nil {
		return err
	}
	switch *format {
	case "text":
		_, err = io.WriteString(out, human(r))
		return err
	case "json":
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(r)
	default:
		return fmt.Errorf("unknown format %q", *format)
	}
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		if err == flag.ErrHelp {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
