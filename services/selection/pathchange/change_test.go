package pathchange_test

import (
	pc "github.com/3rkes/ci-verification-layer/services/selection/pathchange"
	"reflect"
	"strings"
	"testing"
)

func TestDirections(t *testing.T) {
	long := strings.Repeat("界", 1024)
	changes := []pc.Change{{Status: pc.Modified, Path: "src/a"}, {Status: pc.Added, Path: long}, {Status: pc.Deleted, Path: "src/A"}, {Status: pc.Renamed, OldPath: "old name", Path: "dir/new:name"}}
	want := []pc.Pair{{Before: "src/a", After: "src/a"}, {After: long}, {Before: "src/A"}, {Before: "old name", After: "dir/new:name"}}
	got, err := pc.Validate(changes)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, %v", got, err)
	}
	if got, err := pc.Validate(nil); err != nil || len(got) != 0 {
		t.Fatalf("empty: %v, %v", got, err)
	}
}

func reject(t *testing.T, changes ...pc.Change) {
	t.Helper()
	if got, err := pc.Validate(changes); err == nil || got != nil {
		t.Fatalf("expected atomic rejection, got %v, %v", got, err)
	}
}

func TestInvalidPaths(t *testing.T) {
	for _, p := range []string{"", ".", "..", "/abs", "a/", "a//b", "./a", "a/../b", "a/./b", "C:rel", "d:/abs", "a\\b", "a\x00b", "a\nb", "a\x7f", "\xff", "\ufffd", strings.Repeat("x", 1025)} {
		reject(t, pc.Change{Status: pc.Modified, Path: p})
		reject(t, pc.Change{Status: pc.Renamed, Path: "dst", OldPath: p})
		reject(t, pc.Change{Status: pc.Renamed, Path: p, OldPath: "src"})
	}
}

func TestConflicts(t *testing.T) {
	rename := pc.Change{Status: pc.Renamed, Path: "dst", OldPath: "src"}
	reject(t, pc.Change{Status: "copied", Path: "p"})
	reject(t, pc.Change{Status: pc.Renamed, Path: "p", OldPath: "p"})
	for _, s := range []pc.Status{pc.Added, pc.Modified, pc.Deleted} {
		reject(t, pc.Change{Status: s, Path: "p", OldPath: "old"})
		for _, p := range []string{"src", "dst"} {
			c := pc.Change{Status: s, Path: p}
			reject(t, c, c)
			reject(t, c, rename)
			reject(t, rename, c)
		}
	}
	reject(t, pc.Change{Status: pc.Added, Path: "p"}, pc.Change{Status: pc.Deleted, Path: "p"})
	for _, c := range []pc.Change{{Status: pc.Renamed, Path: "dst", OldPath: "other"}, {Status: pc.Renamed, Path: "other", OldPath: "src"}, {Status: pc.Renamed, Path: "other", OldPath: "dst"}} {
		reject(t, rename, c)
	}
}
