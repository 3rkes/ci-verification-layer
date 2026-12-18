// Package coveragebuilder persists normalized full-run coverage and resolves it
// into a file-to-tests index for one exact revision and discovery inventory.
package coveragebuilder

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"slices"

	"github.com/3rkes/ci-verification-layer/services/selection/coverageinput"
)

const (
	version = "coverage-map.v1"
	maxBytes = 8 << 20
	maxEntries = 65536
)

// Reference is trusted publication metadata returned only after a successful
// write. The digest identifies the exact object even across repeated builds.
type Reference struct {
	Repo, Head string
	Digest [sha256.Size]byte
}

// Store implementations honor cancellation and the supplied read limit.
type Store interface {
	Put(context.Context, Reference, []byte) error
	Get(context.Context, Reference, int) ([]byte, error)
}

type document struct {
	Version string `json:"version"`
	coverageinput.Binding
	InventoryID string `json:"inventory_id"`
	Tests []coverageinput.Test `json:"tests"`
}

func bounded(run coverageinput.FullRun, events [][]byte) bool {
	if len(run.Inventory) > maxEntries || len(events) > maxEntries {
		return false
	}
	remaining := maxBytes
	for _, s := range []string{run.Repo, run.Head, run.Runner, run.Run, run.Attempt, run.InventoryID} {
		if len(s) > 4096 {
			return false
		}
	}
	for _, id := range run.Inventory {
		if len(id) > remaining {
			return false
		}
		remaining -= len(id)
	}
	for _, event := range events {
		if len(event) > remaining {
			return false
		}
		remaining -= len(event)
	}
	return true
}

// Build writes only complete evidence. Identical measurements and binding
// produce the same reference regardless of delivery or discovery order.
func Build(ctx context.Context, store Store, run coverageinput.FullRun, events [][]byte) (Reference, error) {
	if store == nil {
		return Reference{}, errors.New("coverage build unavailable")
	}
	return build(ctx, store.Put, run, events)
}

func build(ctx context.Context, put func(context.Context, Reference, []byte) error, run coverageinput.FullRun, events [][]byte) (Reference, error) {
	if ctx.Err() != nil || !bounded(run, events) {
		return Reference{}, errors.New("coverage build unavailable")
	}
	e := coverageinput.Normalize(run, events)
	if !e.Usable {
		return Reference{}, errors.New("incomplete or invalid full-run coverage")
	}
	data, err := json.Marshal(document{version, e.Binding, e.InventoryID, e.Tests})
	if err != nil || len(data) > maxBytes {
		return Reference{}, errors.New("coverage object exceeds format limits")
	}
	ref := Reference{e.Repo, e.Head, sha256.Sum256(data)}
	if err := put(ctx, ref, data); err != nil {
		return Reference{}, err
	}
	if err := ctx.Err(); err != nil {
		return Reference{}, err
	}
	return ref, nil
}

// Result contains no candidate evidence when FullSuite is true.
type Result struct {
	FullSuite bool
	Coverage map[string][]string
}

// Resolve accepts the trusted reference from Build and independently supplied
// expected run and discovery metadata. The caller owns the selection deadline.
func Resolve(ctx context.Context, store Store, ref Reference, expected coverageinput.FullRun) Result {
	full := Result{FullSuite: true}
	if ctx.Err() != nil || store == nil || !bounded(expected, nil) || expected.Inventory == nil ||
		!expected.Complete || !expected.CoverageComplete || ref.Repo != expected.Repo || ref.Head != expected.Head {
		return full
	}
	data, err := store.Get(ctx, ref, maxBytes)
	if err != nil || len(data) > maxBytes || sha256.Sum256(data) != ref.Digest {
		return full
	}
	var d document
	if json.Unmarshal(data, &d) != nil || d.Version != version || d.Binding != expected.Binding ||
		d.InventoryID != expected.InventoryID || len(d.Tests) != len(expected.Inventory) {
		return full
	}
	ids := slices.Clone(expected.Inventory)
	slices.Sort(ids)
	index := make(map[string][]string)
	for i, test := range d.Tests {
		if test.ID != ids[i] || test.Coverage == nil {
			return full
		}
		for _, path := range test.Coverage {
			index[path] = append(index[path], test.ID)
		}
	}
	if ctx.Err() != nil {
		return full
	}
	return Result{Coverage: index}
}
