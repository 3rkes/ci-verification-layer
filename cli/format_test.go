package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestFormatterCLI(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"full_suite":false,"confidence":1,"tests":["pick"],"skip_reasons":{"omit":"unchanged"}}`))
	}))
	defer s.Close()
	for _, tc := range []struct{ runner, file, name string }{
		{"go", "pkg", "TestSuite/a+b/[1]"}, {"pytest", "a.py", "TestSuite::test_item[a+b.$]"}, {"jest", "a.test.js", "suite (a+b)[1].$"}, {"vitest", "a.test.js", "suite (a+b)[1].$"},
	} {
		t.Run(tc.runner, func(t *testing.T) {
			input := filepath.Join(t.TempDir(), "inventory.json")
			run := func(rows [][]string) string {
				data, err := json.Marshal(rows)
				if err != nil {
					t.Fatal(err)
				}
				if err = os.WriteFile(input, data, 0600); err != nil {
					t.Fatal(err)
				}
				cmd := exec.Command(os.Args[0], "-api", s.URL, "-base", strings.Repeat("a", 40), "-head", strings.Repeat("b", 40), "-repo", "org/repo", "-runner", tc.runner, "-min-confidence", "1", "-inventory", input)
				cmd.Env = append(os.Environ(), "CI_SELECT_TEST_CHILD=1")
				cmd.Stdin = strings.NewReader("changed\x00")
				b, err := cmd.Output()
				if err != nil {
					t.Fatal(err)
				}
				return string(b)
			}
			rows := [][]string{{"omit", "b" + tc.file[1:], tc.name}, {"pick", tc.file, tc.name}}

			if tc.runner == "go" {
				rows[0][1] = "otherpkg"
			}
			gold, err := os.ReadFile("testdata/format/" + tc.runner + ".json")
			if err != nil {
				t.Fatal(err)
			}
			if got := run(rows); got != string(gold) {
				t.Fatalf("got %s want %s", got, gold)
			}
			rows[0][0] = "unknown"
			if got := run(rows); got != "{\"full_suite\":true}\n" {
				t.Fatal(got)
			}
		})
	}
}

func TestExactNameSelection(t *testing.T) {
	for _, runner := range []string{"jest", "vitest", "go", "pytest"} {
		files := []string{"a.js", "b.js"}
		names := []string{`x (a+b)|[.]^$\?`, "else"}
		switch runner {
		case "go":
			files = []string{"a", "b"}
			names = []string{"TestX/a+b/[.]", "TestOther"}
		case "pytest":
			files = []string{"a.py", "b.py"}
			names = []string{"test_x[a+b.$]", "test_else"}
		}
		d := decision{Tests: []string{"a", "d"}, Reasons: map[string]string{"b": "why", "c": "why"}}
		rows := [][]string{{"a", files[0], names[0]}, {"b", files[0], names[1]}, {"c", files[1], names[0]}, {"d", files[1], names[1]}}
		got := format(runner, rows, d)
		if got.Full {
			t.Fatal(runner)
		}
		if runner == "pytest" {
			if !reflect.DeepEqual(got.Argv, [][]string{{"--", "./a.py::" + names[0], "./b.py::" + names[1]}}) {
				t.Fatal(got)
			}
			continue
		}
		if len(got.Argv) != 2 {
			t.Fatal(got)
		}
		for i, args := range got.Argv {
			if runner == "go" {
				if len(args) != 5 || args[3] != "-count=1" || args[4] != "./"+files[i] {
					t.Fatal(args)
				}
				parts := strings.Split(names[i], "/")
				for j, p := range strings.Split(args[2], "/") {
					re := regexp.MustCompile(p)
					if !re.MatchString(parts[j]) || re.MatchString(parts[j]+"extra") {
						t.Fatal(args)
					}
				}
				continue
			}
			if args[len(args)-1] != "./"+files[i] {
				t.Fatal(args)
			}
			re := regexp.MustCompile(strings.TrimPrefix(args[1], "--testNamePattern="))
			if !re.MatchString(names[i]) || re.MatchString(names[1-i]) || re.MatchString("x"+names[i]) {
				t.Fatal(args)
			}
		}
	}
}
func TestUnsupportedSelectorFallsBack(t *testing.T) {
	d := decision{Tests: []string{"a"}, Reasons: map[string]string{"b": "why"}}
	for _, tc := range []struct{ runner, f, n, g, m string }{
		{"vitest", "a.js", "x", "sub/a.js", "x"}, {"jest", "a.js", "x", "a.js", "X"}, {"jest", "a.js", "x", "a.js", "x"},
		{"go", "...", "TestA", "b", "TestB"}, {"go", "a.go", "TestA", "b", "TestB"}, {"go", "pkg", "TestA", "pkg", "TestA/sub"},
		{"pytest", "a.py", "test_x", "a.py", "test_x[1]"}, {"pytest", "a.py", "test_x[a::b]", "b.py", "test_y"},
	} {
		got := format(tc.runner, [][]string{{"a", tc.f, tc.n}, {"b", tc.g, tc.m}}, d)
		if !reflect.DeepEqual(got, decision{Full: true}) {
			t.Fatal(tc, got)
		}
	}
	if !format("go", nil, decision{}).Full {
		t.Fatal("empty selection")
	}
}

// Confirm Go interprets whole path alternatives independently, including a
// literal pipe in a component. Check pass events so zero matches cannot pass.
func TestGoPackagePlan(t *testing.T) {
	d := decision{Tests: []string{"one", "two"}, Reasons: map[string]string{"near": "suffix", "cross": "different parent"}}
	rows := [][]string{{"one", "pkg", "TestSuite/a+b/[1]"}, {"two", "pkg", "TestOther/x|y"}, {"near", "pkg", "TestSuite/a+b/[1]extra"}, {"cross", "pkg", "TestOther/a+b"}}
	got := format("go", rows, d)
	if got.Full || len(got.Argv) != 1 {
		t.Fatal(got)
	}
	args := append([]string{"test", "-json"}, got.Argv[0][1:]...)
	cmd := exec.Command("go", args...)
	cmd.Dir = "testdata/smoke"
	data, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, data)
	}
	passed := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var event struct{ Action, Test string }
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatal(err)
		}
		if event.Action == "pass" && event.Test != "" {
			passed[event.Test] = true
		}
	}
	want := map[string]bool{"TestSuite": true, "TestSuite/a+b": true, "TestSuite/a+b/[1]": true, "TestOther": true, "TestOther/x|y": true}
	if !reflect.DeepEqual(passed, want) {
		t.Fatalf("passed %v, want %v", passed, want)
	}
}

func TestGoFreshPackageArguments(t *testing.T) {
	rows := [][]string{
		{"second", "internal/pkg", "TestSuite/z"},
		{"root", ".", "TestRoot"},
		{"first", "internal/pkg", "TestSuite/a+b"},
		{"omit", "internal/pkg", "TestSuite/other"},
	}
	d := decision{Tests: []string{"second", "root", "first"}, Reasons: map[string]string{"omit": "unchanged"}}
	want := decision{
		Argv: [][]string{
			{"test", "-run", "^TestRoot$", "-count=1", "."},
			{"test", "-run", `^TestSuite$/^a\+b$|^TestSuite$/^z$`, "-count=1", "./internal/pkg"},
		},
		Tests:   []string{"second", "root", "first"},
		Reasons: map[string]string{"omit": "unchanged"},
	}
	if got := format("go", rows, d); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}

	rows[3][2] = "TestSuite"
	if got := format("go", rows, d); !reflect.DeepEqual(got, decision{Full: true}) {
		t.Fatalf("ambiguous parent and child: got %#v, want full suite only", got)
	}
}
