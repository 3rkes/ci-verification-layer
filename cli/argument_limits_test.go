package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestArgumentLimitsCLI(t *testing.T) {
	for _, runner := range []string{"jest", "vitest", "go", "pytest"} {
		for _, extra := range []int{0, 1} {
			t.Run(fmt.Sprintf("%s/extra=%d", runner, extra), func(t *testing.T) {
				rows := [][]string{{"omit", "omit.py", "TestSkipped"}}
				d := decision{Reasons: map[string]string{"omit": "unchanged"}}
				add := func(file, name string) {
					id := fmt.Sprintf("id%05d", len(d.Tests))
					rows = append(rows, []string{id, file, name})
					d.Tests = append(d.Tests, id)
				}
				if runner == "pytest" {
					// 4096 nodes at 64 bytes each, less the three bytes for "--" and its NUL.
					for i := 0; i < 4096; i++ {
						prefix := fmt.Sprintf("test_%04d_", i)
						size := 64
						if i == 0 {
							size -= 3 - extra
						}
						add("a.py", prefix+strings.Repeat("x", size-len("./a.py::"+prefix)-1))
					}
				} else {
					// Four full patterns together exceed 256 KiB with flags. Only the
					// final group can cross the individual argument limit.
					for group := 0; group < 4; group++ {
						file := fmt.Sprintf("group%d", group)
						remaining := (64 << 10) - 1
						if group == 3 {
							remaining += extra
						}
						if runner != "go" {
							file += ".test.js"
							remaining -= len("--testNamePattern=^(?:)$")
						}
						for i := 0; i < 11; i++ {
							if i > 0 {
								remaining--
							} // alternative separator
							prefix := fmt.Sprintf("Test%d_", i)
							if runner == "go" {
								prefix += "/"
								remaining -= 4 // anchors around both path components
							} // ^ and $
							remaining -= len(prefix)
							if i == 10 {
								add(file, prefix+strings.Repeat("x", remaining))
							} else {
								// Each literal dot becomes two bytes after quoting.
								add(file, prefix+strings.Repeat(".", 3100))
								remaining -= 6200
							}
						}
					}
				}
				plan := format(runner, rows, d)
				if plan.Full {
					t.Fatal("invalid synthetic inventory")
				}
				if runner == "pytest" {
					total := 0
					for _, arg := range plan.Argv[0] {
						total += len(arg) + 1
					}
					if total != (256<<10)+extra {
						t.Fatalf("invocation size %d", total)
					}
				} else {
					index := 1
					if runner == "go" {
						index = 2
					}
					for i, args := range plan.Argv {
						want := 64 << 10
						if i == 3 {
							want += extra
						}
						if n := len(args[index]) + 1; n != want {
							t.Fatalf("group %d size %d, want %d", i, n, want)
						}
					}
				}
				runArgumentPlan(t, runner, rows, plan, extra != 0)
			})
		}
	}
}

func runArgumentPlan(t *testing.T, runner string, rows [][]string, plan decision, oversized bool) {
	t.Helper()
	marshal := func(v any) []byte {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	data := marshal(rows)
	body := marshal(map[string]any{"full_suite": false, "confidence": 1, "tests": plan.Tests, "skip_reasons": plan.Reasons})
	if len(data) > 1<<20 || len(body) > 1<<20 {
		t.Fatal("fixture exceeds input bounds")
	}
	input := filepath.Join(t.TempDir(), "inventory.json")
	if err := os.WriteFile(input, data, 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(body) }))
	defer server.Close()
	cmd := exec.Command(os.Args[0], "-api", server.URL, "-base", strings.Repeat("a", 40), "-head", strings.Repeat("b", 40), "-repo", "org/repo", "-runner", runner, "-min-confidence", "1", "-inventory", input)
	cmd.Env = append(os.Environ(), "CI_SELECT_TEST_CHILD=1")
	cmd.Stdin = strings.NewReader("changed\x00")
	got, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	type plain decision
	want := append(marshal(plain(plan)), '\n')
	if oversized {
		want = []byte("{\"full_suite\":true}\n")
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("unexpected stdout (%d bytes, want %d): %.100s", len(got), len(want), got)
	}
}

func TestArgumentLimitLaterInvocation(t *testing.T) {
	arg := strings.Repeat("é", 32767) + "x"
	d := decision{Argv: [][]string{{"first"}, {arg, arg, arg, arg, ""}}, Tests: []string{"pick"}, Reasons: map[string]string{"omit": "unchanged"}}
	got, err := json.Marshal(d)
	if err != nil || string(got) != "{\"full_suite\":true}" {
		t.Fatalf("later invocation overflow: %.100s %v", got, err)
	}
}

func TestArgumentHandoffWriteError(t *testing.T) {
	// No flags yields a full-suite decision. A read-only stdout must still fail.
	out, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "CI_SELECT_TEST_CHILD=1")
	cmd.Stdout = out
	if err := cmd.Run(); err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 {
		t.Fatalf("want exit 1 for failed stdout write, got %v", err)
	}
}

func TestArgumentLimitsPreserveIDOnlyDecision(t *testing.T) {
	const response = `{"full_suite":false,"confidence":1,"tests":["pick"],"skip_reasons":{"omit":"unchanged"}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		w.Write([]byte(response))
	}))
	defer server.Close()
	cmd := exec.Command(os.Args[0], "-api", server.URL, "-base", strings.Repeat("a", 40), "-head", strings.Repeat("b", 40), "-repo", "org/repo", "-runner", "pytest", "-min-confidence", "1")
	cmd.Env = append(os.Environ(), "CI_SELECT_TEST_CHILD=1")
	cmd.Stdin = strings.NewReader("changed\x00")
	got, err := cmd.Output()
	const want = `{"full_suite":false,"tests":["pick"],"skip_reasons":{"omit":"unchanged"}}` + "\n"
	if err != nil || string(got) != want {
		t.Fatalf("stdout=%q, err=%v, want %q", got, err, want)
	}
}
