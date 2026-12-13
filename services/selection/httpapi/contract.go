// Package httpapi implements the in-process selection.v1 HTTP boundary.
package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

type Binding struct {
	Version     string `json:"version"`
	Repo        string `json:"repo"`
	BaseSHA     string `json:"base_sha"`
	HeadSHA     string `json:"head_sha"`
	Runner      string `json:"runner"`
	InventoryID string `json:"inventory_id"`
}
type Change struct {
	Status  string `json:"status"`
	Path    string `json:"path"`
	OldPath string `json:"old_path,omitempty"`
}
type Request struct {
	Binding
	Kind         string   `json:"kind"`
	Inventory    []string `json:"inventory"`
	ChangedFiles []Change `json:"changed_files"`
}
type Selection struct {
	Kind   string `json:"kind"`
	TestID string `json:"test_id"`
}
type Reason struct {
	Rule  string   `json:"rule"`
	Score *float64 `json:"score,omitempty"`
}
type Skip struct {
	TestID string `json:"test_id"`
	Reason Reason `json:"reason"`
}
type Decision struct {
	Binding
	Kind           string      `json:"kind"`
	DecisionID     string      `json:"decision_id"`
	FullSuite      bool        `json:"full_suite"`
	FallbackReason string      `json:"fallback_reason,omitempty"`
	Confidence     *float64    `json:"confidence,omitempty"`
	Selected       []Selection `json:"selected"`
	Skipped        []Skip      `json:"skipped"`
}

var sha = regexp.MustCompile("^(?:[0-9a-f]{40}|[0-9a-f]{64})$")
var runnerKind = map[string]string{"pytest": "pytest_nodeid", "jest": "jest_test", "vitest": "vitest_test", "go": "go_test"}

func safeText(s string) bool {
	return s != "" && utf8.ValidString(s) && utf8.RuneCountInString(s) <= 1024 && strings.IndexFunc(s, func(r rune) bool { return r < 32 || r == 127 || r == utf8.RuneError }) < 0
}
func id(s string) bool { return safeText(s) && strings.TrimSpace(s) != "" }
func pathOK(s string) bool {
	if !safeText(s) || strings.Contains(s, "\\") || (len(s) > 1 && s[1] == ':' && ((s[0] >= 'A' && s[0] <= 'Z') || (s[0] >= 'a' && s[0] <= 'z'))) {
		return false
	}
	for _, part := range strings.Split(s, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}
func (b Binding) valid() bool {
	return b.Version == "selection.v1" && id(b.Repo) && sha.MatchString(b.BaseSHA) && sha.MatchString(b.HeadSHA) && runnerKind[b.Runner] != "" && id(b.InventoryID)
}

// Read exact member names and reject duplicates before typed decoding can
// fold case or silently discard an earlier value.
type object map[string]json.RawMessage

func readObject(raw json.RawMessage) (object, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	t, e := dec.Token()
	if e != nil || t != json.Delim('{') {
		return nil, false
	}
	m := object{}
	for dec.More() {
		k, e := dec.Token()
		if e != nil {
			return nil, false
		}
		name, ok := k.(string)
		if !ok {
			return nil, false
		}
		if _, ok := m[name]; ok {
			return nil, false
		}
		var v json.RawMessage
		if dec.Decode(&v) != nil {
			return nil, false
		}
		m[name] = v
	}
	_, e = dec.Token()
	if e != nil {
		return nil, false
	}
	_, e = dec.Token()
	return m, e == io.EOF
}
func (m object) exact(keys ...string) bool {
	if len(m) != len(keys) {
		return false
	}
	for _, k := range keys {
		if _, ok := m[k]; !ok {
			return false
		}
	}
	return true
}
func decode(raw []byte) (Request, bool) {
	var r Request
	if !utf8.Valid(raw) {
		return r, false
	}
	m, ok := readObject(raw)
	if !ok {
		return r, false
	}
	// Decode only exact binding keys, independently of the remaining payload.
	for key, dst := range map[string]*string{"version": &r.Version, "repo": &r.Repo, "base_sha": &r.BaseSHA, "head_sha": &r.HeadSHA, "runner": &r.Runner, "inventory_id": &r.InventoryID} {
		if json.Unmarshal(m[key], dst) != nil {
			return Request{}, false
		}
	}
	if !r.Binding.valid() || !m.exact("version", "repo", "base_sha", "head_sha", "runner", "inventory_id", "kind", "inventory", "changed_files") {
		return r, false
	}
	var changes []json.RawMessage
	if json.Unmarshal(m["kind"], &r.Kind) != nil || r.Kind != "request" || json.Unmarshal(m["inventory"], &r.Inventory) != nil || r.Inventory == nil || json.Unmarshal(m["changed_files"], &changes) != nil || changes == nil {
		return r, false
	}
	seen := map[string]bool{}
	for _, s := range r.Inventory {
		if !id(s) || seen[s] {
			return r, false
		}
		seen[s] = true
	}
	seenChange := map[Change]bool{}
	r.ChangedFiles = make([]Change, 0, len(changes))
	for _, raw := range changes {
		fields, ok := readObject(raw)
		var c Change
		if !ok || json.Unmarshal(raw, &c) != nil || !pathOK(c.Path) {
			return r, false
		}
		switch c.Status {
		case "renamed":
			if !fields.exact("status", "path", "old_path") || !pathOK(c.OldPath) {
				return r, false
			}
		case "modified", "added", "deleted":
			if !fields.exact("status", "path") {
				return r, false
			}
		default:
			return r, false
		}
		if seenChange[c] {
			return r, false
		}
		seenChange[c] = true
		r.ChangedFiles = append(r.ChangedFiles, c)
	}
	return r, true
}
func unit(p *float64) bool { return p != nil && *p >= 0 && *p <= 1 }
func (r Reason) valid() bool {
	return r.Rule == "outside_coverage_and_import_graph" && r.Score == nil || r.Rule == "model_score" && unit(r.Score)
}
func (d Decision) valid(r Request, cutoff *float64) bool {
	if d.Binding != r.Binding || d.Kind != "response" || !id(d.DecisionID) || d.Selected == nil || d.Skipped == nil {
		return false
	}
	if d.FullSuite {
		switch d.FallbackReason {
		case "invalid_data", "unsupported_version", "error", "timeout", "low_confidence", "unknown_selector", "unsafe_change", "missing_evidence":
			return len(d.Selected) == 0 && len(d.Skipped) == 0 && d.Confidence == nil
		}
		return false
	}
	if d.FallbackReason != "" || !unit(d.Confidence) || !unit(cutoff) || *d.Confidence < *cutoff || len(d.Selected) == 0 {
		return false
	}
	remaining := map[string]bool{}
	for _, s := range r.Inventory {
		remaining[s] = true
	}
	for _, s := range d.Selected {
		if s.Kind != runnerKind[r.Runner] || !remaining[s.TestID] {
			return false
		}
		delete(remaining, s.TestID)
	}
	for _, s := range d.Skipped {
		if !s.Reason.valid() || !remaining[s.TestID] {
			return false
		}
		delete(remaining, s.TestID)
	}
	return len(remaining) == 0
}
