package main

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"
)

func vitestBudgetFixture(files int) ([][]string, decision, [][]string) {
	var rows, argv [][]string
	d := decision{Reasons: make(map[string]string)}
	for i := range files {
		id := fmt.Sprintf("id%04d", i)
		file := fmt.Sprintf("spec/%04d.test.ts", i)
		name := fmt.Sprintf("case %04d", i)
		rows = append(rows, []string{id, file, name})
		if i < 500 {
			d.Tests = append(d.Tests, id)
			argv = append(argv, []string{"run", "--testNamePattern=^(?:" + name + ")$", "./" + file})
		} else {
			d.Reasons[id] = "unaffected " + id
		}
	}
	return rows, d, argv
}

func TestVitestComparisonBudget(t *testing.T) {
	for _, files := range []int{1999, 2000, 2001} {
		t.Run(fmt.Sprintf("%d_files", files), func(t *testing.T) {
			rows, d, argv := vitestBudgetFixture(files)
			reasons := maps.Clone(d.Reasons)
			for _, order := range []string{"original", "reversed inventory", "reversed selection"} {
				switch order {
				case "reversed inventory":
					slices.Reverse(rows)
				case "reversed selection":
					slices.Reverse(d.Tests)
				}
				tests := slices.Clone(d.Tests)
				got := format("vitest", rows, d)
				if files == 2001 {
					if !reflect.DeepEqual(got, decision{Full: true}) {
						t.Fatalf("%s: expected only full_suite", order)
					}
					continue
				}
				if got.Full || !slices.Equal(got.Tests, tests) || !maps.Equal(got.Reasons, reasons) {
					t.Fatalf("%s: expected selection and skip reasons to be preserved", order)
				}
				if len(got.Argv) != len(argv) {
					t.Fatalf("%s: got %d commands, want %d", order, len(got.Argv), len(argv))
				}
				for i, want := range argv {
					if !slices.Equal(got.Argv[i], want) {
						t.Fatalf("%s: argv[%d] = %q, want %q", order, i, got.Argv[i], want)
					}
				}
			}
		})
	}
}

func TestVitestCaseInsensitiveNameAmbiguityBelowBudget(t *testing.T) {
	rows, d, _ := vitestBudgetFixture(1999)
	// Keep all 1,999 files and add a skipped test in a selected file.
	rows = append(rows, []string{"extra", rows[0][1], "other"})
	d.Reasons["extra"] = "unaffected"
	if format("vitest", rows, d).Full {
		t.Fatal("distinct names in the same file should allow selection")
	}
	rows[len(rows)-1][2] = "CASE 0000"
	if got := format("vitest", rows, d); !reflect.DeepEqual(got, decision{Full: true}) {
		t.Fatal("case-insensitive name collision should return only full_suite")
	}
}
