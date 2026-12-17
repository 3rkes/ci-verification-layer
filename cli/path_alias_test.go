package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPathAliasCLI(t *testing.T) {
	for _, tc := range []struct {
		runner, suffix string
		group, single  []string
	}{
		{"pytest", ".py", []string{"--", "./src/unit.py::TestAlpha", "./src/unit.py::TestBeta"}, []string{"--", "./other/control.py::TestGamma"}},
		{"jest", ".js", []string{"--runTestsByPath", "--testNamePattern=^(?:TestAlpha|TestBeta)$", "--", "./src/unit.js"}, []string{"--runTestsByPath", "--testNamePattern=^(?:TestGamma)$", "--", "./other/control.js"}},
		{"vitest", ".js", []string{"run", "--testNamePattern=^(?:TestAlpha|TestBeta)$", "./src/unit.js"}, []string{"run", "--testNamePattern=^(?:TestGamma)$", "./other/control.js"}},
		{"go", "", []string{"test", "-run", "^TestAlpha$|^TestBeta$", "./src/unit"}, []string{"test", "-run", "^TestGamma$", "./other/control"}},
	} {
		t.Run(tc.runner, func(t *testing.T) {
			const one = `{"full_suite":false,"confidence":1,"tests":["q7"],"skip_reasons":{"k2":"stable","m9":"unchanged"}}`
			const both = `{"full_suite":false,"confidence":1,"tests":["q7","k2"],"skip_reasons":{"m9":"unchanged"}}`
			const control = `{"full_suite":false,"confidence":1,"tests":["m9"],"skip_reasons":{"q7":"unaffected","k2":"stable"}}`
			full := decision{Full: true}
			run := func(t *testing.T, other string, reverse bool, response string, want decision) {
				t.Helper()
				rows := [][]string{
					{"q7", "src/unit" + tc.suffix, "TestBeta"},
					{"k2", other + tc.suffix, "TestAlpha"},
					{"m9", "other/control" + tc.suffix, "TestGamma"},
				}
				if reverse {
					slices.Reverse(rows)
				}
				data, err := json.Marshal(rows)
				if err != nil {
					t.Fatal(err)
				}
				input := filepath.Join(t.TempDir(), "inventory.json")
				if err := os.WriteFile(input, data, 0600); err != nil {
					t.Fatal(err)
				}
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Write([]byte(response))
				}))
				defer server.Close()
				cmd := exec.Command(os.Args[0], "-api", server.URL, "-base", strings.Repeat("a", 40), "-head", strings.Repeat("b", 40), "-repo", "org/repo", "-runner", tc.runner, "-min-confidence", "1", "-inventory", input)
				cmd.Env = append(os.Environ(), "CI_SELECT_TEST_CHILD=1")
				cmd.Stdin = strings.NewReader("changed\x00")
				got, err := cmd.Output()
				if err != nil {
					t.Fatal(err)
				}
				expected, err := json.Marshal(want)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != string(expected)+"\n" {
					t.Fatalf("other=%s reverse=%t response=%s got %q want %s", other, reverse, response, got, expected)
				}
			}
			for _, other := range []string{"Src/unit", "src/Unit"} {
				for _, reverse := range []bool{false, true} {
					run(t, other, reverse, one, full)
					run(t, other, reverse, both, full)
					run(t, other, reverse, control, decision{Argv: [][]string{tc.single}, Tests: []string{"m9"}, Reasons: map[string]string{"q7": "unaffected", "k2": "stable"}})
				}
			}
			run(t, "src/unit", false, both, decision{Argv: [][]string{tc.group}, Tests: []string{"k2", "q7"}, Reasons: map[string]string{"m9": "unchanged"}})
			if tc.runner == "vitest" {
				run(t, "nested/SRC/unit", false, one, full)
			}
		})
	}
}
