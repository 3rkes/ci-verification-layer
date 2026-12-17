// Package coverageinput normalizes in-memory test-events.v1 deliveries for one full run.
package coverageinput

import (
	"bytes"
	"encoding/json"
	"io"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Binding identifies the expected run independently of its event stream.
type Binding struct {
	Repo    string `json:"repo"`
	Head    string `json:"head_sha"`
	Runner  string `json:"runner"`
	Run     string `json:"run_id"`
	Attempt string `json:"run_attempt_id"`
}

// FullRun supplies trusted discovery and collection metadata. Complete means the
// entire full run was collected; CoverageComplete attests to untruncated measurements.
type FullRun struct {
	Binding
	InventoryID                string
	Inventory                  []string
	Complete, CoverageComplete bool
}

// Test contains the union across measured attempts. A nil Coverage is unknown;
// a non-nil empty slice is measured-empty. Only use paths when Evidence.Usable.
type Test struct {
	ID       string   `json:"test_id"`
	Coverage []string `json:"coverage"`
}
type Evidence struct {
	Binding
	InventoryID string   `json:"inventory_id"`
	Usable      bool     `json:"usable"`
	Reasons     []string `json:"reasons"`
	Tests       []Test   `json:"tests"`
}

type event struct {
	Binding
	Version       string   `json:"version"`
	ID            string   `json:"test_id"`
	AttemptNumber int64    `json:"test_attempt"`
	Result        string   `json:"result"`
	Observed      string   `json:"observed_at"`
	Duration      *int64   `json:"duration_ms"`
	Coverage      []string `json:"coverage"`
}

var sha = regexp.MustCompile("^(?:[0-9a-f]{40}|[0-9a-f]{64})$")
var drive = regexp.MustCompile("^[a-zA-Z]:")
var observedTimeWire = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}([.][0-9]+)?Z$`)

func textOK(s string) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= 1024 && !strings.ContainsFunc(s, func(r rune) bool { return r < 32 || r == 127 })
}
func idOK(s string) bool { return textOK(s) && strings.TrimSpace(s) != "" }
func (b Binding) valid() bool {
	return idOK(b.Repo) && sha.MatchString(b.Head) && slices.Contains([]string{"go", "pytest", "jest", "vitest"}, b.Runner) && idOK(b.Run) && idOK(b.Attempt)
}
func pathOK(p string) bool {
	return textOK(p) && p != "" && p != "." && p != ".." && !strings.HasPrefix(p, "../") && !path.IsAbs(p) && !strings.Contains(p, "\\") && !drive.MatchString(p) && path.Clean(p) == p
}

// Reject ambiguous objects before decoding: encoding/json normally folds field
// names, replaces invalid Unicode, and silently accepts duplicate members.
func decode(raw []byte) (event, bool) {
	var e event
	if !utf8.Valid(raw) || !json.Valid(raw) || !validEscapes(raw) {
		return e, false
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	if tok, _ := d.Token(); tok != json.Delim('{') {
		return e, false
	}
	seen := map[string]bool{}
	for d.More() {
		tok, _ := d.Token()
		key := tok.(string)
		switch key {
		case "version", "repo", "head_sha", "runner", "run_id", "run_attempt_id", "test_id", "test_attempt", "result", "observed_at", "duration_ms", "coverage":
		default:
			return e, false
		}
		var v json.RawMessage
		if seen[key] || d.Decode(&v) != nil || bytes.Equal(v, []byte("null")) {
			return e, false
		}
		seen[key] = true
	}
	if _, err := d.Token(); err != nil {
		return e, false
	}
	if _, err := d.Token(); err != io.EOF {
		return e, false
	}
	if json.Unmarshal(raw, &e) != nil || e.Version != "test-events.v1" || !e.Binding.valid() || !idOK(e.ID) || e.AttemptNumber < 1 || e.Duration == nil || *e.Duration < 0 {
		return e, false
	}
	if !slices.Contains([]string{"passed", "failed", "skipped", "error"}, e.Result) || !observedTimeWire.MatchString(e.Observed) {
		return e, false
	}
	if _, err := time.Parse(time.RFC3339Nano, e.Observed); err != nil {
		return e, false
	}
	slices.Sort(e.Coverage)
	for i, p := range e.Coverage {
		if !pathOK(p) || (i > 0 && p == e.Coverage[i-1]) {
			return e, false
		}
	}
	return e, true
}

// JSON syntax has already been checked. Reject unpaired UTF-16 surrogates.
func validEscapes(b []byte) bool {
	for i := 0; i < len(b); i++ {
		if b[i] != '\\' {
			continue
		}
		i++
		if b[i] != 'u' {
			continue
		}
		unit := strings.ToLower(string(b[i+1 : i+5]))
		i += 4
		if unit < "d800" || unit > "dfff" {
			continue
		}
		if unit > "dbff" || len(b) <= i+6 || string(b[i+1:i+3]) != "\\u" {
			return false
		}
		low := strings.ToLower(string(b[i+3 : i+7]))
		if low < "dc00" || low > "dfff" {
			return false
		}
		i += 6
	}
	return true
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// Normalize never opens a path. Each delivery must be one JSON event object.
func Normalize(run FullRun, deliveries [][]byte) Evidence {
	out := Evidence{Binding: run.Binding, InventoryID: run.InventoryID, Tests: []Test{}}
	reasons := map[string]bool{}
	if !run.Binding.valid() {
		reasons["invalid_binding"] = true
	}
	if !run.Complete {
		reasons["partial_run"] = true
	}
	if !run.CoverageComplete {
		reasons["incomplete_coverage"] = true
	}
	if run.Inventory == nil || !idOK(run.InventoryID) {
		reasons["invalid_inventory"] = true
	}
	type observation struct {
		paths         map[string]bool
		seen, unknown bool
	}
	inventory := map[string]*observation{}
	ids := slices.Clone(run.Inventory)
	slices.Sort(ids)
	for _, id := range ids {
		if !idOK(id) || inventory[id] != nil {
			reasons["invalid_inventory"] = true
			continue
		}
		inventory[id] = &observation{paths: map[string]bool{}}
	}
	type key struct {
		id      string
		attempt int64
	}
	events := map[key]event{}
	for _, raw := range deliveries {
		e, ok := decode(raw)
		if !ok {
			reasons["invalid_event"] = true
			continue
		}
		if e.Binding != run.Binding {
			reasons["binding_mismatch"] = true
			continue
		}
		obs := inventory[e.ID]
		if obs == nil {
			reasons["orphan_test"] = true
			continue
		}
		if e.Coverage == nil {
			reasons["unknown_coverage"] = true
			obs.unknown = true
		}
		k := key{e.ID, e.AttemptNumber}
		if previous, exists := events[k]; exists {
			if !reflect.DeepEqual(previous, e) {
				reasons["conflicting_duplicate"] = true
				obs.unknown = true
			}
			continue
		}
		events[k] = e
		obs.seen = true
		for _, p := range e.Coverage {
			obs.paths[p] = true
		}
	}
	for _, id := range slices.Compact(ids) {
		obs := inventory[id]
		if obs == nil {
			continue
		}
		test := Test{ID: id}
		if !obs.seen {
			reasons["missing_test"] = true
		} else if !obs.unknown && run.CoverageComplete {
			test.Coverage = sortedKeys(obs.paths)
		}
		out.Tests = append(out.Tests, test)
	}
	out.Reasons = sortedKeys(reasons)
	out.Usable = len(reasons) == 0
	return out
}
