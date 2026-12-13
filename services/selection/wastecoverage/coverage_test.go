package wastecoverage_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/coverageinput"
	"github.com/3rkes/ci-verification-layer/services/selection/httpapi"
)

// classify compares normalized measurements with the independently declared report scope.
func classify(expected, collected []httpapi.Change, evidence coverageinput.Evidence, test string) string {
	if !evidence.Usable || len(expected) == 0 || !slices.Equal(expected, collected) {
		return "unknown"
	}
	for _, row := range evidence.Tests {
		if row.ID != test || row.Coverage == nil {
			continue
		}
		for _, change := range expected {
			if slices.Contains(row.Coverage, change.Path) || (change.Status == "renamed" && slices.Contains(row.Coverage, change.OldPath)) {
				return "covered"
			}
		}
		return "unrelated"
	}
	return "unknown"
}

func TestWasteCoverageEvidence(t *testing.T) {
	const head = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	run := coverageinput.FullRun{
		Binding:     coverageinput.Binding{Repo: "example/widgets", Head: head, Runner: "go", Run: "full", Attempt: "1"},
		InventoryID: "inventory-1", Inventory: []string{"TestWidget"}, Complete: true, CoverageComplete: true,
	}
	scope := []httpapi.Change{{Status: "renamed", OldPath: "src/old.go", Path: "src/new.go"}, {Status: "modified", Path: "src/shared.go"}}
	cases := []struct {
		name        string
		paths       []string
		fault, want string
	}{
		{"old path", []string{"src/old.go"}, "", "covered"},
		{"new path", []string{"src/new.go"}, "", "covered"},
		{"other declared change", []string{"src/shared.go"}, "", "covered"},
		{"independent disjoint", []string{"src/other.go"}, "", "unrelated"},
		{"explicit measured empty", []string{}, "", "unrelated"},
		{"absent event", []string{"src/other.go"}, "absent", "unknown"},
		{"missing measurement", nil, "", "unknown"},
		{"missing old path", []string{"src/other.go"}, "old path", "unknown"},
		{"missing other change", []string{"src/other.go"}, "partial scope", "unknown"},
		{"wrong schema", []string{"src/other.go"}, "version", "unknown"},
		{"stale revision", []string{"src/other.go"}, "revision", "unknown"},
		{"partial coverage", []string{"src/other.go"}, "partial coverage", "unknown"},
		{"wrong test", []string{"src/other.go"}, "test", "unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			observed := slices.Clone(scope)
			metadata := run
			event := map[string]any{"version": "test-events.v1", "repo": "example/widgets", "head_sha": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "runner": "go", "run_id": "full", "run_attempt_id": "1", "test_id": "TestWidget", "test_attempt": 1, "result": "passed", "duration_ms": 3, "observed_at": "2026-12-01T00:00:00Z"}
			if tc.paths != nil {
				event["coverage"] = tc.paths
			}
			switch tc.fault {
			case "old path":
				observed[0].OldPath = ""
			case "partial scope":
				observed = observed[:1]
			case "revision":
				event["head_sha"] = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
			case "version":
				event["version"] = "test-events.v2"
			case "partial coverage":
				metadata.CoverageComplete = false
			case "test":
				event["test_id"] = "TestOther"
			}
			raw, err := json.Marshal(event)
			if err != nil {
				t.Fatal(err)
			}
			deliveries := [][]byte{raw}
			if tc.fault == "absent" {
				deliveries = nil
			}
			evidence := coverageinput.Normalize(metadata, deliveries)
			if got := classify(scope, observed, evidence, "TestWidget"); got != tc.want {
				t.Fatalf("got %s, want %s (normalization reasons %v)", got, tc.want, evidence.Reasons)
			}
		})
	}
}
