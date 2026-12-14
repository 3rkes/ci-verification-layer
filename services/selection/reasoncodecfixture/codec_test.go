// Package reasoncodecfixture exercises a synthetic JSON envelope offline.
package reasoncodecfixture

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"testing"

	ev "github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

type batch struct {
	Decision ev.DecisionID           `json:"decision"`
	Reasons  map[ev.TestID]ev.Reason `json:"reasons"`
}

// decode uses the merged store's admission rules on an isolated in-memory batch.
func decode(data []byte, decision ev.DecisionID, omitted []ev.TestID) (*ev.Memory, error) {
	var b batch
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	if b.Decision != decision {
		return nil, fmt.Errorf("evidence belongs to decision %q", b.Decision)
	}
	var m ev.Memory
	if err := m.Save(decision, omitted, b.Reasons); err != nil {
		return nil, err
	}
	return &m, nil
}

func TestReasonRoundTrip(t *testing.T) {
	ids := []ev.TestID{"suite/A", "suite/a", "suite/a ", "suite/B"}
	for _, value := range []float64{0, math.Copysign(0, -1), math.SmallestNonzeroFloat64, math.Nextafter(1, 0), 1} {
		zero := 0.0
		reasons := []ev.Reason{{Rule: ev.OutsideGraph}, {Rule: ev.ModelScore, Score: &value}, {Rule: ev.ModelScore, Score: &zero}, {Rule: ev.OutsideGraph}}
		var first []byte
		for pass := 0; pass < 2; pass++ {
			b := batch{"decision-A", map[ev.TestID]ev.Reason{}}
			for i := range ids {
				j := i
				if pass == 1 {
					j = len(ids) - 1 - i
				}
				b.Reasons[ids[j]] = reasons[j]
			}
			data, err := json.Marshal(b)
			if err != nil {
				t.Fatal(err)
			}
			if pass == 0 {
				first = data
			} else if !bytes.Equal(data, first) {
				t.Fatalf("unstable encoding: %s vs %s", first, data)
			}
			m, err := decode(data, b.Decision, ids)
			if err != nil {
				t.Fatal(err)
			}
			for i, id := range ids {
				got, err := m.Lookup(b.Decision, id)
				want := reasons[i]
				if err != nil || got.Rule != want.Rule || (got.Score == nil) != (want.Score == nil) {
					t.Fatalf("%q: got %+v, err %v, want %+v", id, got, err, want)
				}
				if want.Score != nil && math.Float64bits(*got.Score) != math.Float64bits(*want.Score) {
					t.Fatalf("%q: score %v, want %v", id, *got.Score, *want.Score)
				}
			}
		}
	}
}

func TestRejectInvalidEvidence(t *testing.T) {
	for _, tc := range []struct{ name, decision, reason string }{
		{"unknown", "A", `{"rule":"future"}`},
		{"absent", "A", `{"rule":"model_score"}`},
		{"null", "A", `{"rule":"model_score","score":null}`},
		{"string", "A", `{"rule":"model_score","score":"0"}`},
		{"negative", "A", `{"rule":"model_score","score":-0.01}`},
		{"above_one", "A", `{"rule":"model_score","score":1.01}`},
		{"overflow", "A", `{"rule":"model_score","score":1e999}`},
		{"scored_graph_rule", "A", `{"rule":"outside_coverage_and_import_graph","score":0}`},
		{"other_decision_same_test", "B", `{"rule":"model_score","score":0}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := fmt.Sprintf(`{"decision":"%s","reasons":{"suite/A":%s}}`, tc.decision, tc.reason)
			if m, err := decode([]byte(data), "A", []ev.TestID{"suite/A"}); err == nil || m != nil {
				t.Fatalf("accepted %s", data)
			}
		})
	}
}
