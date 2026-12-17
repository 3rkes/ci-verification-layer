package typedfixture

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"slices"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/httpapi"
)

//go:embed testdata/expected.json
var manifest string

//go:embed testdata/request.json
var candidate string

// Synthetic records only. Nothing in the plan is executed.
type plan struct {
	Command [2]string
	Result  string
}

type expectation struct {
	Repo, Base, Run, Attempt, Runner string
	InventoryID                      string `json:"inventory_id"`
	SelectorKind                     string `json:"selector_kind"`
	Checkout                         struct{ Head, Tree string }
	Roster                           []string
	Change                           httpapi.Change
	Full                             plan
}

type witness struct {
	Repo, Run, Attempt, Tree string
	Trusted                  bool
}

func observed() witness {
	return witness{
		Repo: "example/action-fixture", Run: "local-42", Attempt: "2",
		Tree: "cccccccccccccccccccccccccccccccccccccccc", Trusted: true,
	}
}

func sameRoster(ids, roster []string) bool {
	return len(roster) == 2 && roster[0] != roster[1] && len(ids) == 2 &&
		slices.Contains(ids, roster[0]) && slices.Contains(ids, roster[1])
}

// A matching input reaches only a spy. No selection decision is modeled here.
func check(w expectation, got witness, body []byte, selector func(httpapi.Request)) *plan {
	var r httpapi.Request
	if !got.Trusted || got.Repo != w.Repo || got.Run != w.Run || got.Attempt != w.Attempt ||
		got.Tree != w.Checkout.Tree || json.Unmarshal(body, &r) != nil ||
		r.Version != "selection.v1" || r.Kind != "request" || r.Repo != w.Repo ||
		r.BaseSHA != w.Base || r.HeadSHA != w.Checkout.Head || r.Runner != w.Runner ||
		r.InventoryID != w.InventoryID || !slices.Equal(r.ChangedFiles, []httpapi.Change{w.Change}) ||
		!sameRoster(r.Inventory, w.Roster) {
		return &w.Full
	}
	selector(r)
	return nil
}

func encode(t *testing.T, r httpapi.Request) []byte {
	t.Helper()
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestActionRequestFixture(t *testing.T) {
	var want expectation
	if err := json.Unmarshal([]byte(manifest), &want); err != nil {
		t.Fatal(err)
	}
	original := plan{[2]string{"pytest", "--junitxml=results/full.xml"}, "results/full.xml"}
	if want.Full != original || want.SelectorKind != "pytest_nodeid" {
		t.Fatal("unexpected full plan or selector kind")
	}

	body := []byte(candidate)
	var request httpapi.Request
	if err := json.Unmarshal(body, &request); err != nil {
		t.Fatal(err)
	}
	// Exact typed round trip also catches extra fields, duplicates and explicit old_path.
	var compact bytes.Buffer
	if err := json.Compact(&compact, body); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(compact.Bytes(), encode(t, request)) {
		t.Fatal("wire fixture differs from typed serialization")
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(body, &keys); err != nil || len(keys) != 9 {
		t.Fatal("expected nine request fields")
	}
	for _, key := range []string{"version", "kind", "repo", "base_sha", "head_sha", "runner", "inventory_id", "inventory", "changed_files"} {
		if keys[key] == nil {
			t.Fatalf("missing %s", key)
		}
	}

	t.Run("matching", func(t *testing.T) {
		calls := 0
		full := check(want, observed(), body, func(httpapi.Request) { calls++ })
		if calls != 1 || full != nil {
			t.Fatal("matching input did not reach selector exactly once")
		}
	})

	reject := func(t *testing.T, b []byte, got witness) {
		t.Helper()
		calls := 0
		full := check(want, got, b, func(httpapi.Request) { calls++ })
		if calls != 0 || full == nil || *full != original {
			t.Fatalf("calls=%d full=%+v", calls, full)
		}
	}
	for name, mutate := range map[string]func(*httpapi.Request){
		"runner":                  func(r *httpapi.Request) { r.Runner = "jest" },
		"inventory_id":            func(r *httpapi.Request) { r.InventoryID = "fixture-2" },
		"same_count_substitution": func(r *httpapi.Request) { r.Inventory[1] = "fixture/other" },
		"duplicate":               func(r *httpapi.Request) { r.Inventory[1] = r.Inventory[0] },
		"partial":                 func(r *httpapi.Request) { r.Inventory = r.Inventory[:1] },
		"head":                    func(r *httpapi.Request) { r.HeadSHA = r.BaseSHA },
		"base":                    func(r *httpapi.Request) { r.BaseSHA = r.HeadSHA },
		"path":                    func(r *httpapi.Request) { r.ChangedFiles[0].Path = "other.py" },
		"status":                  func(r *httpapi.Request) { r.ChangedFiles[0].Status = "added" },
	} {
		t.Run(name, func(t *testing.T) {
			var r httpapi.Request
			if err := json.Unmarshal(body, &r); err != nil {
				t.Fatal(err)
			}
			mutate(&r)
			reject(t, encode(t, r), observed())
		})
	}
	for name, mutate := range map[string]func(*witness){
		"unchanged_body_wrong_tree": func(w *witness) { w.Tree = "dddddddddddddddddddddddddddddddddddddddd" },
		"stale_attempt":             func(w *witness) { w.Attempt = "1" },
		"wrong_run":                 func(w *witness) { w.Run = "local-41" },
		"wrong_repo":                func(w *witness) { w.Repo = "example/other" },
		"untrusted":                 func(w *witness) { w.Trusted = false },
	} {
		t.Run(name, func(t *testing.T) {
			got := observed()
			mutate(&got)
			reject(t, body, got)
		})
	}
}
