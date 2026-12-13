package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestFixtures(t *testing.T) {
	for _, c := range []struct{ name, history, reason, minutes, coverage, priced, cents string }{
		{"complete", "complete", "", "50", "complete", "50", "120"},
		{"partial_rates", "complete", "", "50", "partial", "20", "60"},
		{"known_empty", "complete", "", "0", "complete", "0", "0"},
		{"missing_history", "unavailable", "missing_history", "unknown", "unavailable", "unknown", "unknown"},
		{"created_window_gap", "partial", "truncated", "unknown", "unavailable", "unknown", "unknown"},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, format := range []string{"json", "text"} {
				args := []string{"--case", c.name, "--format", format, "--include-model"}
				var first string
				for _, locale := range []string{"C", "C.UTF-8"} {
					t.Setenv("LC_ALL", locale)
					var out bytes.Buffer
					if err := run(args, &out); err != nil {
						t.Fatal(err)
					}
					if first != "" && first != out.String() {
						t.Fatal("output changed with locale")
					}
					first = out.String()
				}
				if format == "text" {
					lines := []string{"Observation window (UTC): [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)", "History completeness: " + c.history, "Observed job minutes: " + c.minutes, "Rate coverage: " + c.coverage, "Priced job minutes: " + c.priced, "Modeled cost (USD cents): " + c.cents, "Actual billing: unknown", "Waste attribution: unknown", "Realized savings: unknown", "Selector savings: unknown"}
					if c.reason != "" {
						lines = append(lines, "Coverage reason: "+c.reason)
					}
					for _, line := range lines {
						if !strings.Contains("\n"+first, "\n"+line+"\n") {
							t.Errorf("missing line %q", line)
						}
					}
					continue
				}
				var got map[string]any
				if err := json.Unmarshal([]byte(first), &got); err != nil {
					t.Fatal(err)
				}
				var reason any
				if c.reason != "" {
					reason = c.reason
				}
				want := map[string]any{"source": "Synthetic GitHub Actions fixture", "case": c.name, "window": map[string]any{"from_utc": "2026-11-01T00:00:00Z", "to_utc": "2026-12-01T00:00:00Z"}, "history_completeness": c.history, "coverage_reason": reason, "observed_job_minutes": jsonNumber(t, c.minutes), "actual_billing": nil, "waste_attribution": nil, "realized_savings": nil, "selector_savings": nil, "model_estimate": map[string]any{"basis": "Synthetic per-change rates (fixture v1)", "currency": "USD", "coverage": c.coverage, "priced_job_minutes": jsonNumber(t, c.priced), "cost_cents": jsonNumber(t, c.cents)}}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("got %#v; want %#v", got, want)
				}
			}
		})
	}
}

func jsonNumber(t *testing.T, s string) any {
	t.Helper()
	if s == "unknown" {
		return nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		t.Fatal(err)
	}
	return float64(n)
}

func TestModelOptional(t *testing.T) {
	for _, format := range []string{"json", "text"} {
		var out bytes.Buffer
		if err := run([]string{"--format", format}, &out); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(out.String()), "model") {
			t.Fatalf("unexpected model: %s", out.String())
		}
	}
}

func TestInvalidArguments(t *testing.T) {
	for _, args := range [][]string{{"--case", "live"}, {"--format", "csv"}, {"extra"}} {
		var out bytes.Buffer
		if err := run(args, &out); err == nil || out.Len() != 0 {
			t.Errorf("args %v: err=%v output=%q", args, err, out.String())
		}
	}
}
