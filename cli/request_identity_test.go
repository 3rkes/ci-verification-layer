package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
)

func TestRequestIdentity(t *testing.T) {
	const response = `{"full_suite":false,"tests":["a"],"skip_reasons":{"b":"unchanged"},"confidence":0.95}`
	const narrow = `{"full_suite":false,"tests":["a"],"skip_reasons":{"b":"unchanged"}}` + "\n"
	const full = `{"full_suite":true}` + "\n"

	for _, width := range []int{40, 64} {
		zero := strings.Repeat("0", width)
		base := zero[:width-2] + "aB"
		head := zero[:width-2] + "aC"
		for _, runner := range []string{"pytest", "jest", "vitest", "go"} {
			for _, tc := range []struct {
				name, base, head, output string
				posts                    int32
			}{
				{"zero-base", zero, head, full, 0},
				{"zero-head", base, zero, full, 0},
				{"valid", base, head, narrow, 1},
			} {
				t.Run(fmt.Sprintf("%d/%s/%s", width, runner, tc.name), func(t *testing.T) {
					t.Parallel()
					var calls atomic.Int32
					server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						calls.Add(1)
						body, err := io.ReadAll(r.Body)
						want := fmt.Sprintf(`{"repo":"org/repo","base_sha":%q,"head_sha":%q,"changed_files":["z/old name","a/new"],"runner":%q}`, tc.base, tc.head, runner)
						if err != nil || r.Method != http.MethodPost || string(body) != want {
							t.Errorf("got %s %s (read error %v), want POST %s", r.Method, body, err, want)
						}
						io.WriteString(w, response)
					}))
					defer server.Close()

					cmd := exec.Command(os.Args[0], "-api", server.URL, "-repo", "org/repo",
						"-base", tc.base, "-head", tc.head, "-runner", runner, "-min-confidence", "0.9")
					cmd.Env = append(os.Environ(), "CI_SELECT_TEST_CHILD=1")
					cmd.Stdin = strings.NewReader("z/old name\x00a/new\x00")
					out, err := cmd.Output()
					if err != nil {
						t.Fatal(err)
					}
					if got := calls.Load(); got != tc.posts || string(out) != tc.output {
						t.Fatalf("got %d requests and %q, want %d and %q", got, out, tc.posts, tc.output)
					}
				})
			}
		}
	}
}
