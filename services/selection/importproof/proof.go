// Package importproof verifies offline import evidence independently of test coverage.
package importproof

import (
	"context"
	"io/fs"
	"slices"
	"strings"
	"unicode"

	"github.com/3rkes/ci-verification-layer/services/selection/httpapi"
)

// Scope is registered independently before reading the graph. Vertices includes
// isolated files. EdgeCount counts distinct directed imports before transport.
type Scope struct {
	Repo, HeadSHA string
	Vertices      []string
	EdgeCount     int
}
type Edge struct{ From, To string }
type Record struct {
	Repo, HeadSHA string
	Complete      bool
	Vertices      []string
	Edges         []Edge
}
type Provider interface {
	Read(ctx context.Context, repo, head string) (*Record, error)
}

func validPath(p string) bool {
	return fs.ValidPath(p) && p != "." && !strings.Contains(p, "\\") && !(len(p) > 1 && p[1] == ':' && ((p[0] >= 'a' && p[0] <= 'z') || (p[0] >= 'A' && p[0] <= 'Z'))) && strings.IndexFunc(p, unicode.IsControl) < 0
}

// Load takes a validated selection.v1 request and a trusted scope. Exactly
// one result is present: an owned graph or the request-bound full-suite decision.
func Load(ctx context.Context, req httpapi.Request, decisionID string, scope Scope, src Provider) (*Record, *httpapi.Decision) {
	fail := func(reason string) (*Record, *httpapi.Decision) {
		if ctx.Err() != nil {
			reason = "timeout"
		}
		return nil, &httpapi.Decision{Binding: req.Binding, Kind: "response", DecisionID: decisionID, FullSuite: true, FallbackReason: reason, Selected: []httpapi.Selection{}, Skipped: []httpapi.Skip{}}
	}
	if ctx.Err() != nil || src == nil || scope.Repo == "" || scope.HeadSHA == "" || scope.Repo != req.Repo || scope.HeadSHA != req.HeadSHA || scope.Vertices == nil || scope.EdgeCount < 0 {
		return fail("missing_evidence")
	}
	vertices := make(map[string]bool, len(scope.Vertices))
	for _, v := range scope.Vertices {
		if !validPath(v) || vertices[v] {
			return fail("missing_evidence")
		}
		vertices[v] = true
	}
	for _, ch := range req.ChangedFiles {
		if !vertices[ch.Path] || (ch.OldPath != "" && !vertices[ch.OldPath]) {
			return fail("missing_evidence")
		}
	}
	record, err := src.Read(ctx, req.Repo, req.HeadSHA)
	if err != nil {
		return fail("error")
	}
	if record == nil || !record.Complete || record.Repo != scope.Repo || record.HeadSHA != scope.HeadSHA || record.Vertices == nil || len(record.Vertices) != len(vertices) || record.Edges == nil || len(record.Edges) != scope.EdgeCount {
		return fail("missing_evidence")
	}
	for _, v := range record.Vertices {
		if !vertices[v] {
			return fail("missing_evidence")
		}
		vertices[v] = false
	}
	seen := make(map[Edge]bool, len(record.Edges))
	for _, edge := range record.Edges {
		_, from := vertices[edge.From]
		_, to := vertices[edge.To]
		if !from || !to || seen[edge] {
			return fail("missing_evidence")
		}
		seen[edge] = true
	}
	out := *record
	out.Vertices = slices.Clone(record.Vertices)
	out.Edges = slices.Clone(record.Edges)
	if ctx.Err() != nil {
		return fail("timeout")
	}
	return &out, nil
}
