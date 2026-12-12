package coveragestore

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func fixture() Snapshot {
	return Snapshot{
		Schema: SchemaV1, Key: Key{"repo-a", "head-a", "inventory-a"}, MeasuredAt: 100,
		Entries: []Entry{{"test-b", []string{"src/b.go", "src/a.go"}}, {"test-a", []string{}}},
	}
}

func openStore(t *testing.T) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, dir
}

var instant = time.Unix(100, 0)

func TestPublication(t *testing.T) {
	s, dir := openStore(t)
	in := fixture()
	name, err := in.Key.name()
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, name)
	if got, err := s.Get(in.Key, instant, instant); got != nil || !errors.Is(err, ErrMissing) {
		t.Fatalf("missing: %v, %v", got, err)
	}
	if err := s.Put(in); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if in.Entries[0].Test != "test-b" || in.Entries[0].Paths[0] != "src/b.go" {
		t.Fatal("publication mutated input")
	}
	slices.Reverse(in.Entries)
	slices.Reverse(in.Entries[1].Paths)
	if err := s.Put(in); err != nil {
		t.Fatalf("reordered retry: %v", err)
	}
	in.MeasuredAt++
	if err := s.Put(in); !errors.Is(err, ErrConflict) {
		t.Fatalf("conflict: %v", err)
	}
	after, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(after, before) {
		t.Fatalf("original changed: %v", err)
	}
	got, err := s.Get(in.Key, instant, instant)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Entries) != 2 || got.Entries[0].Test != "test-a" ||
		got.Entries[0].Paths == nil || len(got.Entries[0].Paths) != 0 {
		t.Fatalf("expected measured-empty test: %+v", got)
	}
}

func TestUnusable(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Snapshot)
		want error
	}{
		{"schema", func(s *Snapshot) { s.Schema++ }, ErrUnsupported},
		{"repo", func(s *Snapshot) { s.Key.Repo = "repo-b" }, ErrMismatch},
		{"head", func(s *Snapshot) { s.Key.Head = "head-b" }, ErrMismatch},
		{"inventory", func(s *Snapshot) { s.Key.Inventory = "inventory-b" }, ErrMismatch},
		{"expired", func(s *Snapshot) { s.MeasuredAt-- }, ErrStale},
		{"future", func(s *Snapshot) { s.MeasuredAt++ }, ErrStale},
		{"absent paths", func(s *Snapshot) { s.Entries[0].Paths = nil }, ErrCorrupt},
		{"truncated", nil, ErrCorrupt},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store, dir := openStore(t)
			s := fixture()
			key := s.Key
			slices.Reverse(s.Entries)
			slices.Sort(s.Entries[1].Paths)
			if tc.edit != nil {
				tc.edit(&s)
			}
			body, err := json.Marshal(s)
			if err != nil {
				t.Fatal(err)
			}
			b := fmt.Appendf(nil, "%x\n%s", sha256.Sum256(body), body)
			if tc.edit == nil {
				b = b[:len(b)-2]
			}
			name, _ := key.name()
			if err := os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
				t.Fatal(err)
			}
			got, err := store.Get(key, instant, instant)
			if got != nil || !errors.Is(err, tc.want) {
				t.Fatalf("got %+v, %v; want nil, %v", got, err, tc.want)
			}
		})
	}
}

func TestConcurrentPublication(t *testing.T) {
	store, dir := openStore(t)
	start := make(chan struct{})
	type result struct {
		index int
		err   error
	}
	const writers = 20
	results := make(chan result, writers)
	for i := range writers {
		go func() {
			in := fixture()
			in.MeasuredAt += int64(i % 2)
			<-start
			results <- result{i, store.Put(in)}
		}()
	}
	close(start)
	outcomes := make([]result, writers)
	for i := range outcomes {
		outcomes[i] = <-results
	}
	got, err := store.Get(fixture().Key, instant, instant.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range outcomes {
		var want error
		if int64(100+r.index%2) != got.MeasuredAt {
			want = ErrConflict
		}
		if !errors.Is(r.err, want) {
			t.Errorf("writer %d: got %v, want %v", r.index, r.err, want)
		}
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 {
		t.Fatalf("unexpected directory contents: %v, %v", files, err)
	}
}

func TestValidationAndBounds(t *testing.T) {
	store, dir := openStore(t)
	for _, value := range []string{"../other", "/abs", "a\\b", "a:b", ".", "a/../b", "a\x00b", strings.Repeat("s", 1025)} {
		s := fixture()
		s.Key.Repo = value
		if err := store.Put(s); !errors.Is(err, ErrMismatch) {
			t.Errorf("invalid identifier accepted: %v", err)
		}
		s = fixture()
		s.Entries[0].Paths = []string{value}
		if err := store.Put(s); !errors.Is(err, ErrCorrupt) {
			t.Errorf("invalid path accepted: %v", err)
		}
	}
	s := fixture()
	s.Entries = make([]Entry, maxItems+1)
	if err := store.Put(s); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("oversized input: %v", err)
	}
	name, _ := s.Key.name()
	target := filepath.Join(dir, name)
	if err := os.WriteFile(target, make([]byte, maxBytes+1), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := store.Get(s.Key, instant, instant); got != nil || !errors.Is(err, ErrCorrupt) {
		t.Fatalf("oversized file: %v, %v", got, err)
	}
}

func TestRejectSymlink(t *testing.T) {
	s, dir := openStore(t)
	in := fixture()
	name, _ := in.Key.name()
	// Both locations are synthetic. A dangling link must be classified as
	// corrupt even when the linked file is absent.
	if err := os.Symlink("synthetic-target", filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Get(in.Key, instant, instant); got != nil || !errors.Is(err, ErrCorrupt) {
		t.Fatalf("symlink read: %v, %v", got, err)
	}
	if err := s.Put(in); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("symlink publication: %v", err)
	}
}
