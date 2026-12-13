package coveragebuilder

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/coverageinput"
)

const (
	localBytes   = 1 << 20
	localEntries = 8192
)

var errLocal = errors.New("local coverage unavailable")

// Local uses a caller-owned private directory. Each regular file consists solely
// of the canonical payload. No identity or timestamp is taken from the filesystem.
type Local struct{ Directory string }

// Measurement is supplied by trusted collection metadata independently of the
// local write. Its digest binds the measurement time to the complete run document.
type Measurement struct {
	Reference  Reference
	MeasuredAt time.Time
}

// Save counts all deliveries and path observations, including repeated deliveries,
// before Build combines attempts. The general producer retains its own larger cap.
func (l Local) Save(ctx context.Context, run coverageinput.FullRun, events [][]byte) (Reference, error) {
	if l.Directory == "" || !bounded(run, events) || len(events) > localEntries || len(run.Inventory) > localEntries {
		return Reference{}, errLocal
	}
	remaining := localEntries - len(events)
	for _, raw := range events {
		if ctx.Err() != nil {
			return Reference{}, ctx.Err()
		}
		var row struct{ Coverage []json.RawMessage }
		if json.Unmarshal(raw, &row) != nil || len(row.Coverage) > remaining {
			return Reference{}, errLocal
		}
		remaining -= len(row.Coverage)
	}
	return build(ctx, l.put, run, events)
}

func (l Local) filename(ref Reference) string {
	return filepath.Join(l.Directory, hex.EncodeToString(ref.Digest[:]))
}

func (l Local) put(ctx context.Context, ref Reference, data []byte) error {
	if len(data) > localBytes || ctx.Err() != nil {
		return errLocal
	}
	f, err := os.CreateTemp(l.Directory, ".coverage-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Rename(f.Name(), l.filename(ref))
}

// LocalResult carries per-test evidence for the snapshot provider. Failures
// request the full suite and leave both payload and evidence at their zero values.
type LocalResult struct {
	FullSuite bool
	Payload   []byte
	Evidence  coverageinput.Evidence
}

func (l Local) Read(ctx context.Context, measured Measurement, expected coverageinput.FullRun, maxAge time.Duration, limit int) LocalResult {
	return l.read(ctx, measured, expected, maxAge, limit, l.open)
}

func (l Local) open(ref Reference, limit int) (io.ReadCloser, error) {
	name := l.filename(ref)
	st, err := os.Lstat(name)
	if err != nil || !st.Mode().IsRegular() || st.Size() > int64(limit) {
		return nil, errLocal
	}
	f, err := os.Open(name)
	if err != nil {
		return nil, errLocal
	}
	opened, err := f.Stat()
	if err != nil || !os.SameFile(st, opened) {
		f.Close()
		return nil, errLocal
	}
	return f, nil
}

// The opener seam allows an offline fixture to stall a read after a real prefix.
func (l Local) read(ctx context.Context, measured Measurement, expected coverageinput.FullRun, maxAge time.Duration, limit int, open func(Reference, int) (io.ReadCloser, error)) LocalResult {
	full := LocalResult{FullSuite: true}
	ref := measured.Reference
	fresh := func() bool {
		age := time.Since(measured.MeasuredAt)
		return !measured.MeasuredAt.IsZero() && maxAge > 0 && age >= 0 && age <= maxAge
	}
	if ctx.Err() != nil || !fresh() || l.Directory == "" || limit <= 0 || !expected.Complete || !expected.CoverageComplete ||
		expected.Inventory == nil || len(expected.Inventory) > localEntries || !bounded(expected, nil) ||
		expected.Repo != ref.Repo || expected.Head != ref.Head {
		return full
	}
	limit = min(limit, localBytes)
	f, err := open(ref, limit)
	if err != nil {
		return full
	}
	closeReader := sync.OnceFunc(func() { _ = f.Close() })
	stop := context.AfterFunc(ctx, closeReader)
	defer func() { stop(); closeReader() }()
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil || len(data) > limit || sha256.Sum256(data) != ref.Digest {
		return full
	}
	var d document
	if json.Unmarshal(data, &d) != nil || d.Version != version || d.Binding != expected.Binding ||
		d.InventoryID != expected.InventoryID || d.Tests == nil || len(d.Tests) != len(expected.Inventory) {
		return full
	}
	ids := slices.Clone(expected.Inventory)
	slices.Sort(ids)
	remaining := localEntries - len(ids)
	for i, test := range d.Tests {
		if ctx.Err() != nil || test.ID != ids[i] || (i > 0 && ids[i-1] == ids[i]) || test.Coverage == nil || len(test.Coverage) > remaining {
			return full
		}
		remaining -= len(test.Coverage)
	}
	if ctx.Err() != nil || !fresh() {
		return full
	}
	return LocalResult{Payload: data, Evidence: coverageinput.Evidence{Binding: d.Binding, InventoryID: d.InventoryID, Usable: true, Tests: d.Tests}}
}
