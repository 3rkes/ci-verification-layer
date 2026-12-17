package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection"
)

func coreReasonResponse(t *testing.T, translate bool) (Decision, Binding) {
	t.Helper()
	data, err := os.ReadFile("../testdata/python.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		ChangedFiles []string `json:"changed_files"`
		Tests        []string
		Coverage     map[string][]string
		Imports      map[string][]string
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	req := Request{Binding: positive(t).Binding, Kind: "request", Inventory: f.Tests}
	req.InventoryID = "python-fixture"
	for _, path := range f.ChangedFiles {
		req.ChangedFiles = append(req.ChangedFiles, Change{Status: "modified", Path: path})
	}
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}

	// A malformed request can also produce invalid_data. Require a real core skip.
	coreSkip := make(chan selection.SkippedTest, 1)
	sel := func(_ context.Context, r Request) (Decision, *float64, error) {
		in := selection.Input{Tests: r.Inventory, Coverage: f.Coverage, Imports: f.Imports}
		for _, change := range r.ChangedFiles {
			in.ChangedFiles = append(in.ChangedFiles, change.Path)
		}
		result, err := selection.Select(in)
		if err != nil {
			return Decision{}, nil, err
		}
		confidence, cutoff := 0.99, 0.8
		d := Decision{Binding: r.Binding, Kind: "response", DecisionID: "python-core", Confidence: &confidence, FullSuite: result.FullSuite}
		for _, id := range result.SelectedTests {
			d.Selected = append(d.Selected, Selection{Kind: "pytest_nodeid", TestID: id})
		}
		for _, skip := range result.SkippedTests {
			rule := skip.Reason
			if translate && rule == selection.SkipOutsideChange {
				rule = "outside_coverage_and_import_graph"
			}
			d.Skipped = append(d.Skipped, Skip{TestID: skip.TestID, Reason: Reason{Rule: rule}})
		}
		if len(result.SkippedTests) == 1 {
			coreSkip <- result.SkippedTests[0]
		}
		return d, &cutoff, nil
	}
	code, got := call(t, NewHandler(sel).(handler), context.Background(), string(body))
	if code != http.StatusOK {
		t.Fatalf("HTTP status %d", code)
	}
	select {
	case skip := <-coreSkip:
		if skip.TestID != "tests/test_health.py::test_healthy" || skip.Reason != selection.SkipOutsideChange {
			t.Fatalf("unexpected core skip %+v", skip)
		}
	default:
		t.Fatal("expected exactly one core skip")
	}
	return got, req.Binding
}

func TestCoreReasonThroughHTTP(t *testing.T) {
	got, binding := coreReasonResponse(t, true)
	want := []Selection{
		{Kind: "pytest_nodeid", TestID: "tests/test_checkout.py::test_total"},
		{Kind: "pytest_nodeid", TestID: "tests/test_money.py::test_rounding"},
		{Kind: "pytest_nodeid", TestID: "tests/test_views.py::test_receipt"},
	}
	skipped := Skip{TestID: "tests/test_health.py::test_healthy", Reason: Reason{Rule: "outside_coverage_and_import_graph"}}
	if got.Binding != binding || got.FullSuite || got.FallbackReason != "" || !slices.Equal(got.Selected, want) || len(got.Skipped) != 1 || got.Skipped[0] != skipped {
		t.Fatalf("unexpected translated response %+v", got)
	}
}

func TestUntranslatedCoreReasonFailsClosed(t *testing.T) {
	got, binding := coreReasonResponse(t, false)
	expectFull(t, got, binding, "invalid_data")
}
