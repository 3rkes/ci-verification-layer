package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestChooseResponseStatus(t *testing.T) {
	const good = `{"full_suite":false,"confidence":1,"tests":["pick"],"skip_reasons":{"omit":"unchanged"}}`
	const full = `{"full_suite":true}` + "\n"
	const ids = `{"full_suite":false,"tests":["pick"],"skip_reasons":{"omit":"unchanged"}}` + "\n"
	inventory := filepath.Join(t.TempDir(), "inventory.json")
	const rows = `[["omit","b.py","TestSuite::test_item[a+b.$]"],["pick","a.py","TestSuite::test_item[a+b.$]"]]`
	if err := os.WriteFile(inventory, []byte(rows), 0600); err != nil {
		t.Fatal(err)
	}
	formatted, err := os.ReadFile("testdata/format/pytest.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []struct {
		name     string
		args     []string
		selected string
	}{
		{"ids", nil, ids},
		{"inventory", []string{"-inventory", inventory}, string(formatted)},
	} {
		for _, tc := range []struct {
			name       string
			status     int
			ranges     []string
			body, want string
		}{
			{"ok", 200, nil, good, mode.selected},
			{"accepted", 202, nil, good, full},
			{"partial", 206, nil, good, full},
			{"multi-status", 207, nil, good, full},
			{"range", 200, []string{"bytes 0-9/100"}, good, full},
			{"blank", 200, []string{""}, good, full},
			{"repeated", 200, []string{"", "bytes 0-9/100"}, good, full},
			{"low-confidence", 200, nil, strings.Replace(good, `"confidence":1`, `"confidence":0.5`, 1), full},
		} {
			t.Run(mode.name+"/"+tc.name, func(t *testing.T) {
				var calls atomic.Int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls.Add(1)
					if r.Method != http.MethodPost {
						t.Errorf("got %s, want POST", r.Method)
					}
					for _, value := range tc.ranges {
						w.Header().Add("Content-Range", value)
					}
					w.WriteHeader(tc.status)
					w.Write([]byte(tc.body))
				}))
				defer server.Close()
				args := []string{"-api", server.URL, "-repo", "org/repo", "-base", strings.Repeat("a", 40), "-head", strings.Repeat("b", 40), "-runner", "pytest", "-min-confidence", "1"}
				cmd := exec.Command(os.Args[0], append(args, mode.args...)...)
				cmd.Env = append(os.Environ(), "CI_SELECT_TEST_CHILD=1")
				cmd.Stdin = strings.NewReader("changed\x00")
				got, err := cmd.Output()
				if err != nil {
					t.Fatalf("expected exit zero: %v", err)
				}
				if n := calls.Load(); n != 1 {
					t.Errorf("got %d requests, want one", n)
				}
				if string(got) != tc.want {
					t.Errorf("stdout = %q, want %q", got, tc.want)
				}
			})
		}
	}
}
