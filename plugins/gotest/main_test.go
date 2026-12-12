package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestFixtureContract(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "wrapper")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	// Capture the very same invocation for byte comparisons (Go embeds timestamps).
	shim := `#!/bin/sh
echo call >> "$CAPTURE/calls"
"$REAL_GO" "$@" > "$CAPTURE/stdout" 2> "$CAPTURE/stderr"
status=$?
cat "$CAPTURE/stdout"
cat "$CAPTURE/stderr" >&2
exit "$status"
`
	if err = os.WriteFile(filepath.Join(dir, "go"), []byte(shim), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("REAL_GO", realGo)
	t.Setenv("CAPTURE", dir)
	t.Setenv("GOTEST_REPO", "repo")
	t.Setenv("GOTEST_HEAD_SHA", strings.Repeat("a", 40))
	t.Setenv("GOTEST_RUN_ID", "run")
	path := filepath.Join(dir, "events")
	var first []byte
	for i, c := range []struct {
		attempt      string
		fail, broken bool
	}{
		{"attempt-a", false, false}, {"attempt-a", false, false}, {"attempt-b", true, false}, {"attempt-c", true, true}, {"attempt-d", false, true},
	} {
		t.Setenv("GOTEST_ATTEMPT_ID", c.attempt)
		t.Setenv("GOTEST_EVENTS", path)
		if c.broken {
			t.Setenv("GOTEST_EVENTS", filepath.Join(dir, "missing", "events"))
		}
		t.Setenv("GOTEST_FIXTURE_FAIL", "0")
		if c.fail {
			t.Setenv("GOTEST_FIXTURE_FAIL", "1")
		}
		cmd := exec.Command(bin, "-count=2", "-coverprofile="+filepath.Join(dir, "coverage"), ".")
		cmd.Dir = "testdata/fixture"
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		want := 0
		if c.fail {
			want = 1
		}
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != want {
			t.Fatalf("run %d: %v %s", i, err, stderr.String())
		}
		if !bytes.Equal(stdout.Bytes(), read(t, filepath.Join(dir, "stdout"))) || !bytes.Equal(stderr.Bytes(), read(t, filepath.Join(dir, "stderr"))) {
			t.Fatal("changed output")
		}
		if got := string(read(t, filepath.Join(dir, "calls"))); got != strings.Repeat("call\n", i+1) {
			t.Fatal("extra invocation")
		}
		if !bytes.Contains(read(t, filepath.Join(dir, "coverage")), []byte("fixture/value.go:")) {
			t.Fatal("missing package coverage evidence")
		}
		if c.broken {
			continue
		}
		data := read(t, path)
		if i == 0 {
			first = data
		}
		if i == 1 && !bytes.Equal(first, data) {
			t.Fatal("retry changed records")
		}
		outcome := "pass"
		if c.fail {
			outcome = "fail"
		}
		seen := map[string]int{}
		for _, line := range bytes.Split(bytes.TrimSpace(data), []byte("\n")) {
			var got map[string]any
			if err := json.Unmarshal(line, &got); err != nil {
				t.Fatal(err)
			}
			id, _ := got["test_id"].(string)
			seen[id]++
			result := outcome
			if id == "example.invalid/fixture:TestSkipped" {
				result = "skip"
			}
			expected := map[string]any{"version": "test-events.v1", "repo": "repo", "head_sha": strings.Repeat("a", 40), "run_id": "run", "attempt_id": c.attempt, "runner": "go", "test_id": id, "occurrence": float64(seen[id]), "outcome": result}
			if !reflect.DeepEqual(got, expected) {
				t.Fatalf("unexpected event %v", got)
			}
		}
		if !reflect.DeepEqual(seen, map[string]int{"example.invalid/fixture:TestOutcome": 2, "example.invalid/fixture:TestOutcome/nested": 2, "example.invalid/fixture:TestSkipped": 2}) {
			t.Fatalf("unexpected inventory %v", seen)
		}
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, errors.New("recording failed") }
func TestObserverFailure(t *testing.T) {
	o := observer{out: failedWriter{}, counts: map[string]int{}}
	for _, s := range []string{"invalid\n", strings.Repeat("x", 1<<20), "x\n", `{"Action":"pass","Package":"p","Test":"T"}` + "\n", "after failure\n"} {
		if n, err := o.Write([]byte(s)); n != len(s) || err != nil {
			t.Fatal(n, err)
		}
	}
	if o.err == nil {
		t.Fatal("missing write failure")
	}
}
