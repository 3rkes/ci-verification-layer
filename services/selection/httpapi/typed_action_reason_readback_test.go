package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

type actionPlan struct {
	Command []string
	Result  string
}

type actionExpectation struct {
	Repo, Base, Run, Attempt, Runner string
	Checkout                         struct{ Head, Tree string }
	InventoryID                      string `json:"inventory_id"`
	SelectorKind                     string `json:"selector_kind"`
	Roster                           []string
	Change                           Change
	Full                             actionPlan
}

type actionWitness struct {
	Repo, Run, Attempt, Tree string
	Trusted                  bool
}

// Only the test caller can release a subset. The handler's response is a candidate.
func releaseActionPlan(ctx context.Context, w actionExpectation, req Request, d Decision, store *reasonevidence.Memory) (actionPlan, []Selection) {
	binding := Binding{Version: "selection.v1", Repo: w.Repo, BaseSHA: w.Base, HeadSHA: w.Checkout.Head, Runner: w.Runner, InventoryID: w.InventoryID}
	if req.Binding != binding || req.Kind != "request" || !slices.Equal(req.ChangedFiles, []Change{w.Change}) ||
		!slices.Equal(req.Inventory, w.Roster) || d.Binding != binding || d.FullSuite || d.Kind != "response" ||
		!slices.Equal(d.Selected, []Selection{{Kind: w.SelectorKind, TestID: w.Roster[0]}}) ||
		!slices.Equal(d.Skipped, []Skip{{TestID: w.Roster[1], Reason: Reason{Rule: reasonevidence.OutsideGraph}}}) {
		return w.Full, nil
	}
	skip := d.Skipped[0]
	reason, err := store.Lookup(reasonevidence.DecisionID(d.DecisionID), reasonevidence.TestID(skip.TestID))
	deadline, ok := ctx.Deadline()
	if err != nil || reason != (reasonevidence.Reason{Rule: skip.Reason.Rule}) || !ok || ctx.Err() != nil || !time.Now().Before(deadline) {
		return w.Full, nil
	}
	return actionPlan{}, d.Selected
}

func TestTypedActionReasonReadback(t *testing.T) {
	for _, tc := range []struct {
		name                                      string
		suppressWrite, wrongTree, badRoster, late bool
	}{
		{name: "new_decision"},
		{name: "stale_other_decision", suppressWrite: true},
		{name: "wrong_checkout", wrongTree: true},
		{name: "same_count_bad_roster", badRoster: true},
		{name: "late_success", late: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			budget := 3 * time.Second
			if tc.late {
				budget = 500 * time.Millisecond
			}
			ctx, cancel := context.WithTimeout(context.Background(), budget)
			defer cancel()
			deadline, _ := ctx.Deadline()

			const dir = "../../../adapters/ci/action/typedfixture/testdata/"
			var want actionExpectation
			var req Request
			read := func(name string, dst any) []byte {
				t.Helper()
				data, err := os.ReadFile(dir + name)
				if err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(data, dst); err != nil {
					t.Fatal(err)
				}
				return data
			}
			read("expected.json", &want)
			body := read("request.json", &req)
			original := actionPlan{[]string{"pytest", "--junitxml=results/full.xml"}, "results/full.xml"}
			if !reflect.DeepEqual(want.Full, original) || len(want.Roster) != 2 || want.Roster[0] == want.Roster[1] || want.SelectorKind != "pytest_nodeid" {
				t.Fatal("invalid frozen expectation")
			}
			observed := actionWitness{Repo: "example/action-fixture", Run: "local-42", Attempt: "2", Tree: "cccccccccccccccccccccccccccccccccccccccc", Trusted: true}
			if tc.wrongTree {
				observed.Tree = "dddddddddddddddddddddddddddddddddddddddd"
			}
			if tc.badRoster {
				req.Inventory[0] = "fixture/substitute"
				var err error
				body, err = json.Marshal(req)
				if err != nil {
					t.Fatal(err)
				}
			}

			var store reasonevidence.Memory
			const fresh = "fixture-new"
			omitted := reasonevidence.TestID(want.Roster[1])
			reason := reasonevidence.Reason{Rule: reasonevidence.OutsideGraph}
			save := func(id reasonevidence.DecisionID) error {
				return store.Save(id, []reasonevidence.TestID{omitted}, map[reasonevidence.TestID]reasonevidence.Reason{omitted: reason})
			}
			if tc.suppressWrite {
				if err := save("fixture-old"); err != nil {
					t.Fatal(err)
				}
			}
			var calls atomic.Int32
			selector := func(inner context.Context, r Request) (Decision, *float64, error) {
				calls.Add(1)
				if got, ok := inner.Deadline(); !ok || !got.Equal(deadline) || inner.Err() != nil {
					return Decision{}, nil, errors.New("caller deadline lost")
				}
				confidence, cutoff := 0.99, 0.8
				candidate := Decision{Binding: r.Binding, Kind: "response", DecisionID: fresh, Confidence: &confidence,
					Selected: []Selection{{Kind: "pytest_nodeid", TestID: r.Inventory[0]}},
					Skipped:  []Skip{{TestID: r.Inventory[1], Reason: Reason{Rule: reason.Rule}}}}
				if !tc.suppressWrite {
					if err := save(reasonevidence.DecisionID(candidate.DecisionID)); err != nil {
						return Decision{}, nil, err
					}
				}
				return candidate, &cutoff, nil
			}
			h := NewHandler(func(inner context.Context, r Request) (Decision, *float64, error) {
				if !observed.Trusted || observed.Repo != want.Repo || observed.Run != want.Run || observed.Attempt != want.Attempt || observed.Tree != want.Checkout.Tree {
					return Decision{}, nil, errors.New("unverified checkout")
				}
				return selector(inner, r)
			})
			code, d := call(t, h.(handler), ctx, string(body))
			if code != http.StatusOK {
				t.Fatalf("HTTP %d", code)
			}
			if tc.wrongTree {
				expectFull(t, d, req.Binding, "error")
				if calls.Load() != 0 {
					t.Fatal("wrong checkout reached selector")
				}
			} else {
				if calls.Load() != 1 || d.FullSuite || d.DecisionID != fresh || d.Binding != req.Binding || len(d.Selected) != 1 || len(d.Skipped) != 1 || d.Selected[0].TestID != req.Inventory[0] || d.Skipped[0].TestID != req.Inventory[1] {
					t.Fatalf("expected matching candidate, got %+v", d)
				}
			}
			// A successful candidate arrives at the release gate after the caller's budget.
			if tc.late {
				<-ctx.Done()
			}
			full, subset := releaseActionPlan(ctx, want, req, d, &store)
			if tc.suppressWrite {
				if old, err := store.Lookup("fixture-old", omitted); err != nil || old != reason {
					t.Fatal("missing stale control")
				}
				if _, err := store.Lookup(fresh, omitted); !errors.Is(err, reasonevidence.ErrFullSuite) {
					t.Fatalf("fresh lookup: %v", err)
				}
			}
			if tc.suppressWrite || tc.wrongTree || tc.badRoster || tc.late {
				if !reflect.DeepEqual(full, original) || subset != nil {
					t.Fatalf("unsafe release: %+v %+v", full, subset)
				}
			} else if !reflect.DeepEqual(full, actionPlan{}) || !slices.Equal(subset, []Selection{{Kind: want.SelectorKind, TestID: want.Roster[0]}}) {
				t.Fatalf("expected only reviewed subset, got %+v %+v", full, subset)
			}
		})
	}
}
