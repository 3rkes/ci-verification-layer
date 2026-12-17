package coveragestore

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestSameTimePathReassignment(t *testing.T) {
	// Build fresh slices for each publication and for the independent readback.
	xy := func() []Entry { return []Entry{{"A", []string{"x"}}, {"B", []string{"y"}}} }
	yx := func() []Entry { return []Entry{{"A", []string{"y"}}, {"B", []string{"x"}}} }
	onlyA := func() []Entry { return []Entry{{"A", []string{"x"}}, {"B", []string{}}} }
	onlyB := func() []Entry { return []Entry{{"A", []string{}}, {"B", []string{"x"}}} }

	for _, tc := range []struct {
		name                  string
		original, conflicting func() []Entry
	}{
		{"swap", xy, yx},
		{"reverse swap", yx, xy},
		{"move to empty B", onlyA, onlyB},
		{"move to empty A", onlyB, onlyA},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first, dir := openStore(t)
			second, err := Open(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer second.Close()

			want := Snapshot{Schema: SchemaV1, Key: Key{"repo-a", "head-a", "inventory-a"}, MeasuredAt: 100, Entries: tc.original()}
			in := want
			in.Entries = tc.original()
			if err := first.Put(in); err != nil {
				t.Fatal(err)
			}
			name, err := want.Key.name()
			if err != nil {
				t.Fatal(err)
			}
			dest := filepath.Join(dir, name)
			before, err := os.ReadFile(dest)
			if err != nil {
				t.Fatal(err)
			}

			checkOriginal := func(stage string) {
				t.Helper()
				files, err := os.ReadDir(dir)
				if err != nil {
					t.Fatal(err)
				}
				if len(files) != 1 || files[0].Name() != name {
					t.Fatalf("%s: unexpected files %v", stage, files)
				}
				after, err := os.ReadFile(dest)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(before, after) {
					t.Fatalf("%s: published bytes changed", stage)
				}
				for i, reader := range []*Store{first, second} {
					got, err := reader.Get(want.Key, instant, instant)
					if err != nil {
						t.Fatalf("%s: reader %d: %v", stage, i, err)
					}
					if !reflect.DeepEqual(got, &want) {
						t.Errorf("%s: reader %d got %#v, want %#v", stage, i, got, want)
					}
				}
			}

			in.Entries = tc.conflicting()
			if err := second.Put(in); !errors.Is(err, ErrConflict) {
				t.Fatalf("reassignment: got %v, want ErrConflict", err)
			}
			checkOriginal("after conflict")

			in.Entries = tc.original()
			slices.Reverse(in.Entries)
			if err := second.Put(in); err != nil {
				t.Fatalf("reordered retry: %v", err)
			}
			checkOriginal("after reordered retry")
		})
	}
}
