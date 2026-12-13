package reportartifactfixture

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// Both operands count whole runner-minutes for one synthetic workflow run.
type amount struct {
	Minutes     *int64 `json:"minutes"`
	Denominator string `json:"denominator"`
}

type envelope struct {
	Version  int    `json:"version"`
	Evidence string `json:"evidence"`
	Waste    amount `json:"waste"`
	Total    amount `json:"total"`
}

type completeRow struct {
	WasteMinutes int64
	TotalMinutes int64
}

// Walk the raw fixture before Unmarshal can replace an earlier field.
func checkFixtureKeys(dec *json.Decoder) error {
	token, err := dec.Token()
	if err != nil {
		return err
	}
	switch token {
	case json.Delim('{'):
		seen := make(map[string]bool)
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return err
			}
			// Struct decoding also matches field names case-insensitively.
			name := strings.ToUpper(key.(string))
			if seen[name] {
				return fmt.Errorf("duplicate fixture key %q", key)
			}
			seen[name] = true
			if err := checkFixtureKeys(dec); err != nil {
				return err
			}
		}
	case json.Delim('['):
		for dec.More() {
			if err := checkFixtureKeys(dec); err != nil {
				return err
			}
		}
	default:
		return nil
	}
	_, err = dec.Token()
	return err
}

func readFixture(data []byte) (*completeRow, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := checkFixtureKeys(dec); err != nil {
		return nil, err
	}
	var e envelope
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, err
	}
	if e.Version != 1 {
		return nil, errors.New("unsupported fixture version")
	}
	if e.Evidence != "verified" && e.Evidence != "verified_empty" {
		return nil, errors.New("missing or unknown evidence")
	}
	if e.Total.Minutes == nil || e.Waste.Minutes == nil {
		return nil, errors.New("missing minutes")
	}
	if e.Total.Denominator != "workflow_run" || e.Waste.Denominator != e.Total.Denominator {
		return nil, errors.New("incompatible denominators")
	}
	waste, total := *e.Waste.Minutes, *e.Total.Minutes
	if waste < 0 || waste > total {
		return nil, errors.New("waste outside total")
	}
	if e.Evidence == "verified_empty" && total != 0 {
		return nil, errors.New("nonzero verified-empty total")
	}
	return &completeRow{WasteMinutes: waste, TotalMinutes: total}, nil
}

func TestReportArtifact(t *testing.T) {
	const denominator = "workflow_run"
	number := func(n int64) *int64 { return &n }
	positive := completeRow{WasteMinutes: 3, TotalMinutes: 10}
	for _, tc := range []struct {
		name   string
		change func(*envelope)
		want   *completeRow
	}{
		{"supported", func(*envelope) {}, &positive},
		{"unsupported_version", func(e *envelope) { e.Version = 2 }, nil},
		{"unknown_with_zero", func(e *envelope) {
			e.Evidence = "unknown"
			e.Total.Minutes, e.Waste.Minutes = number(0), number(0)
		}, nil},
		{"verified_empty", func(e *envelope) {
			e.Evidence = "verified_empty"
			e.Total.Minutes, e.Waste.Minutes = number(0), number(0)
		}, &completeRow{}},
		{"nonempty_verified_empty", func(e *envelope) { e.Evidence = "verified_empty" }, nil},
		{"null_total", func(e *envelope) { e.Total.Minutes = nil }, nil},
		{"incompatible_denominators", func(e *envelope) { e.Waste.Denominator = "job_attempt" }, nil},
		{"waste_exceeds_total", func(e *envelope) { e.Waste.Minutes = number(11) }, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := envelope{Version: 1, Evidence: "verified",
				Waste: amount{number(3), denominator}, Total: amount{number(10), denominator}}
			tc.change(&e)
			data, err := json.Marshal(e)
			if err != nil {
				t.Fatal(err)
			}
			checkRow(t, data, tc.want)
		})
	}
	const operand = `{"minutes":0,"denominator":"workflow_run"}`
	t.Run("missing_evidence_state", func(t *testing.T) {
		checkRow(t, []byte(fmt.Sprintf(`{"version":1,"waste":%s,"total":%s}`, operand, operand)), nil)
	})
	t.Run("missing_total", func(t *testing.T) {
		checkRow(t, []byte(fmt.Sprintf(`{"version":1,"evidence":"verified_empty","waste":%s}`, operand)), nil)
	})
}

func TestDuplicateFixtureKeys(t *testing.T) {
	const zero = `{"minutes":0,"denominator":"workflow_run"}`
	for _, tc := range []struct {
		name     string
		evidence string
		total    string
	}{
		{"unknown_then_verified", `"evidence":"unknown","evidence":"verified"`, zero},
		{"verified_then_unknown", `"evidence":"verified","evidence":"unknown"`, zero},
		{"case_variant", `"Evidence":"unknown","evidence":"verified"`, zero},
		{"contradictory_minutes", `"evidence":"verified_empty"`, `{"minutes":7,"minutes":0,"denominator":"workflow_run"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := fmt.Sprintf(`{"version":1,%s,"waste":%s,"total":%s}`, tc.evidence, zero, tc.total)
			checkRow(t, []byte(data), nil)
		})
	}
}

func checkRow(t *testing.T, data []byte, want *completeRow) {
	t.Helper()
	got, err := readFixture(data)
	if want == nil {
		if err == nil || got != nil {
			t.Fatalf("inconsistent input produced row %v, error %v", got, err)
		}
		return
	}
	if err != nil || got == nil || *got != *want {
		t.Fatalf("got row %v, error %v; want %v", got, err, want)
	}
}
