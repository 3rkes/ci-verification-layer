package importproof

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/httpapi"
)

type fake struct {
	record *Record
	err    error
	cancel context.CancelFunc
}

func (f fake) Read(ctx context.Context, repo, head string) (*Record, error) {
	if f.cancel != nil {
		f.cancel()
	}
	return f.record, f.err
}
func fixture() (httpapi.Request, Scope, fake) {
	req := httpapi.Request{Binding: httpapi.Binding{Version: "selection.v1", Repo: "team/synthetic", HeadSHA: strings.Repeat("b", 40), BaseSHA: strings.Repeat("a", 40), Runner: "pytest", InventoryID: "synthetic-inventory"}, Kind: "request", ChangedFiles: []httpapi.Change{{Status: "modified", Path: "src/a.py"}}}
	scope := Scope{req.Repo, req.HeadSHA, []string{"src/a.py", "src/b.py"}, 0}
	return req, scope, fake{record: &Record{req.Repo, req.HeadSHA, true, []string{"src/b.py", "src/a.py"}, []Edge{}}}
}
func TestSyntheticImportProof(t *testing.T) {
	for _, tc := range []struct {
		name  string
		edges []Edge
	}{{"complete_zero_edges", []Edge{}}, {"complete_directed_import", []Edge{{"src/a.py", "src/b.py"}}}} {
		t.Run(tc.name, func(t *testing.T) {
			req, s, f := fixture()
			s.EdgeCount = len(tc.edges)
			f.record.Edges = tc.edges
			graph, decision := Load(context.Background(), req, "decision", s, f)
			if decision != nil || !reflect.DeepEqual(graph, f.record) {
				t.Fatal("expected complete graph")
			}
			f.record.Vertices[0] = "changed"
			if graph.Vertices[0] == "changed" {
				t.Fatal("returned provider-owned storage")
			}
		})
	}
	type edit func(*httpapi.Request, *Scope, *fake)
	for _, tc := range []struct {
		name, reason string
		change       edit
	}{
		{"absent", "missing_evidence", func(_ *httpapi.Request, _ *Scope, f *fake) { f.record = nil }},
		{"incomplete", "missing_evidence", func(_ *httpapi.Request, _ *Scope, f *fake) { f.record.Complete = false }},
		{"wrong_repo", "missing_evidence", func(_ *httpapi.Request, _ *Scope, f *fake) { f.record.Repo = "another/repo" }},
		{"stale_revision", "missing_evidence", func(_ *httpapi.Request, _ *Scope, f *fake) { f.record.HeadSHA = strings.Repeat("c", 40) }},
		{"stale_registration", "missing_evidence", func(_ *httpapi.Request, s *Scope, _ *fake) { s.HeadSHA = strings.Repeat("c", 40) }},
		{"missing_required_change", "missing_evidence", func(r *httpapi.Request, _ *Scope, _ *fake) { r.ChangedFiles[0].Path = "unregistered.py" }},
		{"missing_rename_source", "missing_evidence", func(r *httpapi.Request, _ *Scope, _ *fake) {
			r.ChangedFiles[0].Status = "renamed"
			r.ChangedFiles[0].OldPath = "absent.py"
		}},
		{"missing_isolated_vertex", "missing_evidence", func(_ *httpapi.Request, _ *Scope, f *fake) { f.record.Vertices = f.record.Vertices[:1] }},
		{"same_size_wrong_vertex", "missing_evidence", func(_ *httpapi.Request, _ *Scope, f *fake) { f.record.Vertices[0] = "src/c.py" }},
		{"duplicate_vertex", "missing_evidence", func(_ *httpapi.Request, _ *Scope, f *fake) { f.record.Vertices[0] = f.record.Vertices[1] }},
		{"ambiguous_scope", "missing_evidence", func(_ *httpapi.Request, s *Scope, _ *fake) { s.Vertices[1] = s.Vertices[0] }},
		{"missing_scope", "missing_evidence", func(_ *httpapi.Request, s *Scope, _ *fake) { s.Vertices = nil }},
		{"omitted_edges", "missing_evidence", func(_ *httpapi.Request, _ *Scope, f *fake) { f.record.Edges = nil }},
		{"truncated_edges", "missing_evidence", func(_ *httpapi.Request, s *Scope, _ *fake) { s.EdgeCount = 1 }},
		{"dangling_edge", "missing_evidence", func(_ *httpapi.Request, s *Scope, f *fake) {
			s.EdgeCount = 1
			f.record.Edges = []Edge{{"src/a.py", "other.py"}}
		}},
		{"duplicate_edge", "missing_evidence", func(_ *httpapi.Request, s *Scope, f *fake) {
			s.EdgeCount = 2
			e := Edge{"src/a.py", "src/b.py"}
			f.record.Edges = []Edge{e, e}
		}},
		{"provider_error_with_partial_record", "error", func(_ *httpapi.Request, _ *Scope, f *fake) { f.err = errors.New("sensitive-provider-id") }},
		{"cancel_during_read", "timeout", func(_ *httpapi.Request, _ *Scope, _ *fake) {}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req, s, f := fixture()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tc.name == "cancel_during_read" {
				f.cancel = cancel
			}
			tc.change(&req, &s, &f)
			graph, decision := Load(ctx, req, "decision", s, f)
			want := httpapi.Decision{Binding: req.Binding, Kind: "response", DecisionID: "decision", FullSuite: true, FallbackReason: tc.reason, Selected: []httpapi.Selection{}, Skipped: []httpapi.Skip{}}
			if graph != nil || !reflect.DeepEqual(decision, &want) {
				t.Fatal("expected only request-bound full-suite fallback with exact reason")
			}
		})
	}
}
