package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func renderChanges(t *testing.T, rows, format string, model bool) (string, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cases.json")
	data := `{"complete":{"changes":[` + rows + `]}}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err := runWithCases([]string{"--format", format, fmt.Sprintf("--include-model=%t", model)}, &out, path)
	return out.String(), err
}

func TestDuplicateChangeAmounts(t *testing.T) {
	for _, tc := range []struct {
		key, other string
		aliases    []string
	}{
		{"ci_minutes", "rate_cents", []string{"ci_minutes", "CI_MINUTES", `ci_\u006dinutes`, `CI_MINUTE\u017f`}},
		{"rate_cents", "ci_minutes", []string{"rate_cents", "RATE_CENTS", `rate_\u0063ents`, `RATE_CENT\u017f`}},
	} {
		for _, alias := range tc.aliases {
			a, b := `"` + tc.key + `":0`, `"` + alias + `":7`
			for _, pair := range []string{a + "," + b, b + "," + a, a + "," + a} {
				row := fmt.Sprintf(`{%s,"%s":3}`, pair, tc.other)
				for _, format := range []string{"text", "json"} {
					for _, model := range []bool{false, true} {
						out, err := renderChanges(t, row, format, model)
						if err == nil || out != "" {
							t.Errorf("%s %s model=%t: err=%v output=%q", row, format, model, err, out)
						}
					}
				}
			}
		}
	}
}

func TestDistinctChangeRows(t *testing.T) {
	const row = `{"CI_MINUTES":3,"rate_\u0063ents":0,"extra":{"ci_minutes":8}}`
	const rows = row + "," + row + `,{"ci_minutes":2}`
	minutes, priced, cost := 8, 6, 0
	for _, format := range []string{"text", "json"} {
		for _, model := range []bool{false, true} {
			out, err := renderChanges(t, rows, format, model)
			if err != nil {
				t.Fatal(err)
			}
			want := report{Source: "Synthetic GitHub Actions fixture", Case: "complete",
				Window: window{"2026-11-01T00:00:00Z", "2026-12-01T00:00:00Z"}, History: "complete", Minutes: &minutes}
			if model {
				want.Model = &estimate{Basis: "Synthetic per-change rates (fixture v1)", Currency: "USD",
					Coverage: "partial", Priced: &priced, Cost: &cost}
			}
			expected := human(want)
			if format == "json" {
				data, err := json.MarshalIndent(want, "", "  ")
				if err != nil {
					t.Fatal(err)
				}
				expected = string(data) + "\n"
			}
			if out != expected {
				t.Errorf("got %q, want %q", out, expected)
			}
		}
	}
}
