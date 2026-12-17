package coveragestore

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDirectoryPin1382(t *testing.T) {
	root := t.TempDir()
	original, moved := filepath.Join(root, "original"), filepath.Join(root, "moved")
	open1382 := func() *Store {
		t.Helper()
		if err := os.Mkdir(original, 0700); err != nil {
			t.Fatal(err)
		}
		s, err := Open(original)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Close() })
		return s
	}
	first := open1382()
	a, b := fixture(), fixture()
	a.Entries = []Entry{{"test-a", []string{"src/a.go"}}}
	b.Entries = []Entry{{"test-b", []string{"src/b.go"}}}
	if err := first.Put(a); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(original, moved); err != nil {
		t.Fatal(err)
	}
	second := open1382()
	missing1382 := func(s *Store, k Key) {
		t.Helper()
		if got, err := s.Get(k, instant, instant); got != nil || !errors.Is(err, ErrMissing) {
			t.Fatalf("expected missing %v, got %+v, %v", k, got, err)
		}
	}
	missing1382(second, a.Key)
	if err := second.Put(b); err != nil {
		t.Fatal(err)
	}

	for _, phase := range []string{"existing", "new"} {
		t.Run(phase, func(t *testing.T) {
			if phase == "new" {
				a.Key = Key{"repo-a", "head-new", "inventory-a"}
				b.Key = a.Key
				if err := first.Put(a); err != nil {
					t.Fatal(err)
				}
				missing1382(second, a.Key)
				if err := second.Put(b); err != nil {
					t.Fatal(err)
				}
			}
			checkPin1382(t, first, moved, a, b)
			checkPin1382(t, second, original, b, a)
		})
	}
	for _, dir := range []string{moved, original} {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 2 {
			t.Fatalf("%s: expected only two publications, got %v, %v", dir, entries, err)
		}
	}
}

func checkPin1382(t *testing.T, s *Store, dir string, want, other Snapshot) {
	t.Helper()
	name, err := want.Key.name()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	check := func() {
		t.Helper()
		got, err := s.Get(want.Key, instant, instant)
		if err != nil || !reflect.DeepEqual(got, &want) {
			t.Fatalf("%s: got %+v, %v, want %+v", dir, got, err, want)
		}
		after, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatalf("%s changed: %v", path, err)
		}
	}
	check()
	if err := s.Put(want); err != nil {
		t.Fatalf("%s retry: %v", dir, err)
	}
	check()
	if err := s.Put(other); !errors.Is(err, ErrConflict) {
		t.Fatalf("%s conflict: %v", dir, err)
	}
	check()
}
