// Package coveragestore persists synthetic coverage fixtures in a private local
// directory. Its Linux adapter pins the directory for the lifetime of the store.
package coveragestore

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"
)

const (
	SchemaV1 = 1
	maxBytes = 1 << 20
	maxItems = 8192 // entries plus path observations
)

var (
	ErrMissing     = errors.New("snapshot missing")
	ErrStale       = errors.New("snapshot stale")
	ErrCorrupt     = errors.New("invalid coverage snapshot")
	ErrMismatch    = errors.New("snapshot identity mismatch")
	ErrUnsupported = errors.New("unsupported snapshot schema")
	ErrConflict    = errors.New("snapshot key already published")
	idPattern      = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$")
)

type Key struct {
	Repo      string `json:"repo"`
	Head      string `json:"head"`
	Inventory string `json:"inventory"`
}

func (k Key) name() (string, error) {
	if !idPattern.MatchString(k.Repo) || !idPattern.MatchString(k.Head) || !idPattern.MatchString(k.Inventory) {
		return "", ErrMismatch
	}
	b, _ := json.Marshal(k)
	return fmt.Sprintf("%x.snapshot", sha256.Sum256(b)), nil
}

type Entry struct {
	Test  string   `json:"test"`
	Paths []string `json:"paths"` // [] means measured-empty; nil is unknown.
}

type Snapshot struct {
	Schema     int     `json:"schema"`
	Key        Key     `json:"key"`
	MeasuredAt int64   `json:"measured_at_unix"`
	Entries    []Entry `json:"entries"`
}

// canonical bounds the work before sorting, copies caller-owned slices, and
// rejects ambiguous evidence (unknown coverage or a duplicate test identity).
func canonical(s Snapshot) ([]byte, error) {
	if s.Schema != SchemaV1 {
		return nil, ErrUnsupported
	}
	if _, err := s.Key.name(); err != nil {
		return nil, err
	}
	if s.MeasuredAt <= 0 || s.Entries == nil || len(s.Entries) > maxItems {
		return nil, ErrCorrupt
	}
	total := len(s.Entries)
	size := 0
	s.Entries = slices.Clone(s.Entries)
	for i := range s.Entries {
		e := &s.Entries[i]
		if !idPattern.MatchString(e.Test) || e.Paths == nil || len(e.Paths) > maxItems-total {
			return nil, ErrCorrupt
		}
		total += len(e.Paths)
		size += len(e.Test)
		for _, p := range e.Paths {
			if len(p) > 1024 || p == "." || !fs.ValidPath(p) || strings.ContainsAny(p, "\\:") ||
				strings.ContainsFunc(p, func(r rune) bool { return r < 32 || r == 127 }) {
				return nil, ErrCorrupt
			}
			size += len(p)
		}
		if size > maxBytes {
			return nil, ErrCorrupt
		}
		e.Paths = slices.Clone(e.Paths)
		slices.Sort(e.Paths)
		e.Paths = slices.Compact(e.Paths)
	}
	slices.SortFunc(s.Entries, func(a, b Entry) int { return strings.Compare(a.Test, b.Test) })
	for i := 1; i < len(s.Entries); i++ {
		if s.Entries[i-1].Test == s.Entries[i].Test {
			return nil, ErrCorrupt
		}
	}
	body, err := json.Marshal(s)
	if err != nil || len(body)+65 > maxBytes {
		return nil, ErrCorrupt
	}
	// Hash the complete payload so a valid-looking edit cannot silently
	// change measured coverage or its timestamp.
	return fmt.Appendf(nil, "%x\n%s", sha256.Sum256(body), body), nil
}

type Store struct{ dir *os.File }

// Open requires an existing caller-controlled directory, with no untrusted
// writers. All child names are single components relative to the pinned fd.
func Open(dir string) (*Store, error) {
	f, err := os.OpenFile(dir, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	return &Store{dir: f}, nil
}

// Close releases the directory. Call after all reads and writes finish.
func (s *Store) Close() error { return s.dir.Close() }

func (s *Store) read(name string) ([]byte, error) {
	fd, err := syscall.Openat(int(s.dir.Fd()), name, syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrMissing
	}
	if errors.Is(err, syscall.ELOOP) {
		return nil, ErrCorrupt
	}
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxBytes {
		return nil, ErrCorrupt
	}
	b, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if len(b) > maxBytes {
		return nil, ErrCorrupt
	}
	return b, err
}

// Put atomically publishes a completed file without replacing an existing key.
func (s *Store) Put(snapshot Snapshot) error {
	b, err := canonical(snapshot)
	if err != nil {
		return err
	}
	name, _ := snapshot.Key.name()
	dir := fmt.Sprintf("/proc/self/fd/%d", s.dir.Fd())
	f, err := os.CreateTemp(dir, ".coverage-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	err = os.Link(f.Name(), filepath.Join(dir, name))
	if !errors.Is(err, fs.ErrExist) {
		return err
	}
	existing, err := s.read(name)
	if err != nil {
		return err
	}
	if !bytes.Equal(existing, b) {
		return ErrConflict
	}
	return nil
}

// Get returns evidence only on success. The caller supplies the earliest
// acceptable measurement and current time; both boundaries are inclusive.
func (s *Store) Get(key Key, earliest, now time.Time) (*Snapshot, error) {
	name, err := key.name()
	if err != nil {
		return nil, err
	}
	b, err := s.read(name)
	if err != nil {
		return nil, err
	}
	digest, body, ok := bytes.Cut(b, []byte{'\n'})
	sum := sha256.Sum256(body)
	if !ok || string(digest) != hex.EncodeToString(sum[:]) {
		return nil, ErrCorrupt
	}
	var snap Snapshot
	if err := json.Unmarshal(body, &snap); err != nil {
		return nil, ErrCorrupt
	}
	expected, err := canonical(snap)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(expected, b) {
		return nil, ErrCorrupt
	}
	if snap.Key != key {
		return nil, ErrMismatch
	}
	at := time.Unix(snap.MeasuredAt, 0)
	if earliest.IsZero() || now.IsZero() || at.Before(earliest) || at.After(now) {
		return nil, ErrStale
	}
	return &snap, nil
}
