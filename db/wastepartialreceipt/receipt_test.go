package wastepartialreceipt

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The scope and observed subtotal belong to the snapshot. Receipts attest
// coverage of that scope and never contribute to the observed subtotal.
type scope struct {
	Repository   string
	Window       string
	ExpectedRuns *int64
}

type receipt struct {
	Scope    scope
	Coverage string
	Reason   string
}

type snapshot struct {
	Scope           scope
	ObservedRuns    *int64
	ObservedSeconds *int64
	Receipts        []receipt
}

func (s snapshot) coverage() string {
	if len(s.Receipts) == 0 {
		return "missing receipt"
	}
	first := s.Receipts[0]
	for _, r := range s.Receipts {
		if !reflect.DeepEqual(r, first) || !reflect.DeepEqual(r.Scope, s.Scope) {
			return "conflicting evidence"
		}
	}
	if first.Coverage == "partial" {
		return "partial"
	}
	if s.Scope.ExpectedRuns == nil || s.ObservedRuns == nil || s.ObservedSeconds == nil {
		return "unverified evidence"
	}
	if first.Coverage == "complete" && strings.TrimSpace(first.Reason) != "" && s.Scope.Repository != "" && s.Scope.Window != "" &&
		*s.ObservedRuns >= 0 && *s.ObservedRuns == *s.Scope.ExpectedRuns && *s.ObservedSeconds >= 0 &&
		(*s.ObservedRuns > 0 || *s.ObservedSeconds == 0) {
		return "certified complete"
	}
	return "unverified evidence"
}

func load(path string) (snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return snapshot{}, err
	}
	var s snapshot
	err = json.Unmarshal(data, &s)
	return s, err
}

func known(n int64) *int64 { return &n }

func TestReceiptRoundTrip(t *testing.T) {
	window := scope{"fixture/repo", "2030-01", known(2)}
	empty := scope{"fixture/repo", "2030-02", known(0)}
	full := receipt{window, "complete", "all runs accounted for"}
	partial := receipt{window, "partial", "second run evidence unavailable"}
	attestedEmpty := receipt{empty, "complete", "empty window verified"}
	for _, tc := range []struct {
		name  string
		input snapshot
		want  string
	}{
		{"complete", snapshot{window, known(2), known(17), []receipt{full}}, "certified complete"},
		{"partial_observed_subtotal", snapshot{window, known(1), known(11), []receipt{partial}}, "partial"},
		{"missing_receipt_with_observations", snapshot{window, known(2), known(17), nil}, "missing receipt"},
		{"attested_empty", snapshot{empty, known(0), known(0), []receipt{attestedEmpty}}, "certified complete"},
		{"empty_missing_receipt", snapshot{empty, known(0), known(0), nil}, "missing receipt"},
		{"complete_then_partial", snapshot{window, known(2), known(17), []receipt{full, partial}}, "conflicting evidence"},
		{"partial_then_complete", snapshot{window, known(2), known(17), []receipt{partial, full}}, "conflicting evidence"},
		{"receipt_for_other_scope", snapshot{empty, known(0), known(0), []receipt{full}}, "conflicting evidence"},
		{"incomplete_count", snapshot{window, known(1), known(11), []receipt{full}}, "unverified evidence"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "snapshot.json")
			data, err := json.Marshal(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			got, err := load(path)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.input) {
				t.Fatalf("loaded snapshot = %+v, want %+v", got, tc.input)
			}
			if status := got.coverage(); status != tc.want {
				t.Errorf("loaded coverage = %q, want %q", status, tc.want)
			}
		})
	}
}

func TestSerializedEvidence(t *testing.T) {
	const empty = `{
		"Scope":{"Repository":"fixture/repo","Window":"2030-02","ExpectedRuns":0},
		"ObservedRuns":0,"ObservedSeconds":0,
		"Receipts":[{"Scope":{"Repository":"fixture/repo","Window":"2030-02","ExpectedRuns":0},
			"Coverage":"complete","Reason":"attested"}]}`
	for _, tc := range []struct {
		name, old, replacement string
	}{
		{"omitted_expected_count", `,"ExpectedRuns":0`, ""},
		{"null_expected_count", `"ExpectedRuns":0`, `"ExpectedRuns":null`},
		{"omitted_observed_count", `"ObservedRuns":0,`, ""},
		{"null_observed_count", `"ObservedRuns":0`, `"ObservedRuns":null`},
		{"omitted_subtotal", `"ObservedSeconds":0,`, ""},
		{"null_subtotal", `"ObservedSeconds":0`, `"ObservedSeconds":null`},
		{"empty_reason", `"attested"`, `""`},
		{"whitespace_reason", `"attested"`, `"  "`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Removing the expected count from both scope copies keeps them equal.
			wire := strings.ReplaceAll(empty, tc.old, tc.replacement)
			path := filepath.Join(t.TempDir(), "snapshot.json")
			if err := os.WriteFile(path, []byte(wire), 0600); err != nil {
				t.Fatal(err)
			}
			got, err := load(path)
			if err != nil {
				t.Fatal(err)
			}
			if status := got.coverage(); status != "unverified evidence" {
				t.Fatalf("coverage = %q", status)
			}
			switch {
			case strings.Contains(tc.name, "expected_count"):
				if got.Scope.ExpectedRuns != nil {
					t.Fatal("expected count should be unknown")
				}
			case strings.Contains(tc.name, "observed_count"):
				if got.ObservedRuns != nil {
					t.Fatal("observed count should be unknown")
				}
			case strings.Contains(tc.name, "subtotal"):
				if got.ObservedSeconds != nil {
					t.Fatal("subtotal should be unknown")
				}
			}
		})
	}
}

func TestMissingCountPreservesObservedSubtotal(t *testing.T) {
	scope := scope{"fixture/repo", "2030-01", known(2)}
	input := snapshot{scope, nil, known(17), []receipt{{scope, "complete", "attested"}}}
	path := filepath.Join(t.TempDir(), "snapshot.json")
	data, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	got, err := load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, input) || got.coverage() != "unverified evidence" {
		t.Fatalf("loaded snapshot = %+v, coverage = %q", got, got.coverage())
	}
}
