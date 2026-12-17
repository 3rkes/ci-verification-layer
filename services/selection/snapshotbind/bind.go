// Package snapshotbind exercises the offline trusted registration boundary.
package snapshotbind

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/httpapi"
)

// Registration is supplied by the independent registry before any object read.
type Registration struct {
	httpapi.Binding
	Inventory []string
	Run       string
	Attempt   int
	Digest    [sha256.Size]byte
	Measured  time.Time
	Revoked   bool
}

type Row struct {
	TestID string
	Paths  []string
}

// Payload is the team-owned synthetic envelope.
type Payload struct {
	httpapi.Binding
	Run      string
	Attempt  int
	Measured time.Time
	Rows     []Row
}

type Result struct {
	Rows     []Row
	Fallback *httpapi.Decision
}

// Resolve consumes a validated selection.v1 request and a frozen registry view.
// The in-process reader must honor ctx. Freshness is checked again after decoding.
func Resolve(ctx context.Context, req httpapi.Request, records []Registration, read func(context.Context, Registration) ([]byte, error), now func() time.Time, maxAge time.Duration) Result {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	fail := func(reason string) Result {
		if ctx.Err() != nil {
			reason = "timeout"
		}
		return Result{Fallback: &httpapi.Decision{Binding: req.Binding, Kind: "response", DecisionID: "offline-snapshot-fallback", FullSuite: true, FallbackReason: reason, Selected: []httpapi.Selection{}, Skipped: []httpapi.Skip{}}}
	}
	var found *Registration
	for i := range records {
		if records[i].Binding == req.Binding {
			if found != nil {
				return fail("missing_evidence")
			}
			found = &records[i]
		}
	}
	if found == nil || found.Revoked || strings.TrimSpace(found.Run) == "" || found.Attempt < 1 || found.Digest == ([sha256.Size]byte{}) || found.Measured.IsZero() || now == nil || maxAge <= 0 || read == nil {
		return fail("missing_evidence")
	}
	fresh := func() bool {
		current := now()
		if current.IsZero() {
			return false
		}
		age := current.Sub(found.Measured)
		return age >= 0 && age < maxAge
	}
	if found.Inventory == nil || req.Inventory == nil || len(req.Inventory) != len(found.Inventory) || !fresh() {
		return fail("missing_evidence")
	}
	remaining := make(map[string]bool, len(found.Inventory))
	for _, id := range found.Inventory {
		if strings.TrimSpace(id) == "" || remaining[id] {
			return fail("missing_evidence")
		}
		remaining[id] = true
	}
	for _, id := range req.Inventory {
		if !remaining[id] {
			return fail("missing_evidence")
		}
		remaining[id] = false
	}
	if ctx.Err() != nil {
		return fail("timeout")
	}
	key := *found
	key.Inventory = slices.Clone(found.Inventory)
	raw, err := read(ctx, key)
	if err != nil || ctx.Err() != nil || len(raw) > 1<<20 || sha256.Sum256(raw) != found.Digest {
		return fail("missing_evidence")
	}
	var p Payload
	if !decodeEnvelope1371(raw, &p) || p.Binding != found.Binding || p.Run != found.Run || p.Attempt != found.Attempt || !p.Measured.Equal(found.Measured) || p.Rows == nil || len(p.Rows) != len(remaining) {
		return fail("invalid_data")
	}
	observations := len(p.Rows)
	for _, row := range p.Rows {
		if _, ok := remaining[row.TestID]; !ok || row.Paths == nil {
			return fail("invalid_data")
		}
		observations += len(row.Paths)
		if observations > 8192 {
			return fail("invalid_data")
		}
		delete(remaining, row.TestID)
	}
	if !fresh() || ctx.Err() != nil {
		return fail("missing_evidence")
	}
	return Result{Rows: p.Rows}
}

// Consume each exact field once. Struct decoding alone accepts case aliases
// and lets later duplicates overwrite earlier values.
func decodeObject1371(raw []byte, fields map[string]any) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := d.Token(); err != nil || tok != json.Delim('{') {
		return false
	}
	for d.More() {
		tok, err := d.Token()
		name, ok := tok.(string)
		if err != nil || !ok || fields[name] == nil || d.Decode(fields[name]) != nil {
			return false
		}
		delete(fields, name)
	}
	if tok, err := d.Token(); err != nil || tok != json.Delim('}') || len(fields) != 0 {
		return false
	}
	_, err := d.Token()
	return err == io.EOF
}

func decodeEnvelope1371(raw []byte, p *Payload) bool {
	var rows []json.RawMessage
	if !decodeObject1371(raw, map[string]any{
		"version": &p.Version, "repo": &p.Repo, "base_sha": &p.BaseSHA, "head_sha": &p.HeadSHA,
		"runner": &p.Runner, "inventory_id": &p.InventoryID,
		"Run": &p.Run, "Attempt": &p.Attempt, "Measured": &p.Measured, "Rows": &rows,
	}) || rows == nil || len(rows) > 8192 {
		return false
	}
	p.Rows = make([]Row, len(rows))
	for i, rawRow := range rows {
		row := &p.Rows[i]
		if !decodeObject1371(rawRow, map[string]any{"TestID": &row.TestID, "Paths": &row.Paths}) {
			return false
		}
	}
	return true
}
