//go:build linux

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCompleteTraceRequiresExactExecution(t *testing.T) {
	const start = `{"Package":"pkg","Action":"start"}` + "\n"
	const run = `{"Package":"pkg","Action":"run","Test":"TestA"}` + "\n"
	const pass = `{"Package":"pkg","Action":"pass","Test":"TestA"}` + "\n"
	const end = `{"Package":"pkg","Action":"pass"}` + "\n"
	for _, trace := range []string{start + end, start + pass + end, start + run + run + pass + end,
		start + run + pass, start + run + pass + end + "{}", start + run + pass + end + end,
		start + run + `{"Package":"pkg","Action":"run","Test":"TestA/private"}` + pass + end} {
		if completeTrace([]byte(trace), "pkg", "TestA") {
			t.Fatal("accepted ambiguous trace")
		}
	}
	if !completeTrace([]byte(start+run+pass+end), "pkg", "TestA") {
		t.Fatal("lost exact test")
	}
}

func TestIncompleteProfiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile")
	files := map[string]string{"pkg/x.go": "x.go"}
	for _, data := range []string{"", "mode: set\n", "mode: count\npkg/x.go:1.1,2.1 1 1\n",
		"mode: set\npkg/untrusted.go:1.1,2.1 1 1\n", "mode: set\npkg/x.go:1.1,2.1 1 1",
		"mode: set\npkg/x.go:1.1,2.1 1 1\npkg/x.go:1.1,2.1 1 0\n"} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if readProfile(path, files) != nil {
			t.Fatal("accepted incomplete profile")
		}
	}
}

func TestEnrichmentFailurePreservesSpool(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "native")
	destination := filepath.Join(dir, "report")
	const original = "{\"result\":\"failed\"}\n"
	if err := os.WriteFile(source, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if enrich(source, destination, &observer{children: map[string]bool{}}) {
		t.Fatal("published failed measurement")
	}
	data, err := os.ReadFile(source)
	if err != nil || string(data) != original {
		t.Fatalf("native spool changed: %q, %v", data, err)
	}
	if _, err := os.Stat(destination); !os.IsNotExist(err) {
		t.Fatalf("unexpected destination: %v", err)
	}
}
