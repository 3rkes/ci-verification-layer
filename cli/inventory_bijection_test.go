package main

import (
	"reflect"
	"testing"
)

func TestInventoryBijection(t *testing.T) {
	const original = `{"full_suite":false,"confidence":1,"tests":["pick"],"skip_reasons":{"omit":"unchanged"}}`
	const renamed = `{"full_suite":false,"confidence":1,"tests":["omit"],"skip_reasons":{"pick":"unchanged"}}`
	const pattern = `--testNamePattern=^(?:suite \(a\+b\)\[1\]\.\$)$`

	for _, runner := range []struct {
		name, file, other, test string
		argv                    []string
	}{
		{"go", "pkg", "otherpkg", "TestSuite/a+b/[1]", []string{"test", "-run", `^TestSuite$/^a\+b$/^\[1\]$`, "./pkg"}},
		{"pytest", "a.py", "b.py", "TestSuite::test_item[a+b.$]", []string{"--", "./a.py::TestSuite::test_item[a+b.$]"}},
		{"jest", "a.test.js", "b.test.js", "suite (a+b)[1].$", []string{"--runTestsByPath", pattern, "--", "./a.test.js"}},
		{"vitest", "a.test.js", "b.test.js", "suite (a+b)[1].$", []string{"run", pattern, "./a.test.js"}},
	} {
		t.Run(runner.name, func(t *testing.T) {
			for _, tc := range []struct {
				name, response, selected, skipped string
				full                              bool
			}{
				{"exact", original, "pick", "omit", false},
				{"selected_substitution", original, "unknown", "omit", true},
				{"skipped_substitution", original, "pick", "unknown", true},
				{"consistent_id_swap", renamed, "omit", "pick", false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					d := parse([]byte(tc.response), 1)
					if d.Full || len(d.Tests) != 1 || len(d.Reasons) != 1 {
						t.Fatalf("expected a parsed two-ID partition, got %+v", d)
					}
					rows := [][]string{
						{tc.skipped, runner.other, runner.test},
						{tc.selected, runner.file, runner.test},
					}
					want := decision{Full: true}
					if !tc.full {
						want = decision{
							Tests:   []string{tc.selected},
							Reasons: map[string]string{tc.skipped: "unchanged"},
							Argv:    [][]string{runner.argv},
						}
					}
					if got := format(runner.name, rows, d); !reflect.DeepEqual(got, want) {
						t.Fatalf("got %+v, want %+v", got, want)
					}
				})
			}
		})
	}
}

func TestInventoryEmptyAndMissing(t *testing.T) {
	d := parse([]byte(`{"full_suite":false,"confidence":1,"tests":["pick"],"skip_reasons":{"omit":"unchanged"}}`), 1)
	if d.Full {
		t.Fatal("expected a narrowed decision before inventory reconciliation")
	}
	for _, tc := range []struct {
		name string
		rows [][]string
	}{
		{"verified_empty", [][]string{}},
		{"missing", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := format("pytest", tc.rows, d); !reflect.DeepEqual(got, decision{Full: true}) {
				t.Fatalf("expected full suite without a subset, got %+v", got)
			}
		})
	}
}
