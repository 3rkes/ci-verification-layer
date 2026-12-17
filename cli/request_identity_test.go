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

const identityNarrow = `{"full_suite":false,"tests":["a"],"skip_reasons":{"b":"unchanged"}}` + "\n"
const identityFull = `{"full_suite":true}` + "\n"

func TestRequestIdentity(t *testing.T) {
	for _, width := range []int{40, 64} {
		zero := strings.Repeat("0", width)
		base := zero[:width-2] + "aB"
		head := zero[:width-2] + "aC"
		for _, runner := range []string{"pytest", "jest", "vitest", "go"} {
			for _, tc := range []struct {
				name, base, head, output string
				posts                    int32
			}{
				{"zero-base", zero, head, identityFull, 0},
				{"zero-head", base, zero, identityFull, 0},
				{"valid", base, head, identityNarrow, 1},
			} {
				t.Run(fmt.Sprintf("%d/%s/%s", width, runner, tc.name), func(t *testing.T) {
					checkIdentity(t, "org/repo", tc.base, tc.head, runner, tc.posts, tc.output)
				})
			}
		}
	}
}

func TestRepositoryComponentBinding(t *testing.T) {
	for _, width := range []int{40, 64} {
		base := strings.Repeat("a", width)
		head := strings.Repeat("b", width)
		for _, tc := range []struct {
			repo   string
			posts  int32
			output string
		}{
			{"./repo", 0, identityFull},
			{"../repo", 0, identityFull},
			{"org/.", 0, identityFull},
			{"org/..", 0, identityFull},
			{"org/.github", 1, identityNarrow},
			{"org/repo.v2", 1, identityNarrow},
		} {
			t.Run(fmt.Sprintf("%d/%s", width, tc.repo), func(t *testing.T) {
				checkIdentity(t, tc.repo, base, head, "pytest", tc.posts, tc.output)
			})
		}
	}
}

func checkIdentity(t *testing.T, repo, base, head, runner string, posts int32, output string) {
	t.Helper()
	const response = `{"full_suite":false,"tests":["a"],"skip_reasons":{"b":"unchanged"},"confidence":0.95}`
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		body, err := io.ReadAll(r.Body)
		want := fmt.Sprintf(`{"repo":%q,"base_sha":%q,"head_sha":%q,"changed_files":["z/old name","a/new"],"runner":%q}`, repo, base, head, runner)
		if err != nil || r.Method != http.MethodPost || string(body) != want {
			t.Errorf("got %s %s (read error %v), want POST %s", r.Method, body, err, want)
		}
		io.WriteString(w, response)
	}))
	defer server.Close()

	cmd := exec.Command(os.Args[0], "-api", server.URL, "-repo", repo,
		"-base", base, "-head", head, "-runner", runner, "-min-confidence", "0.9")
	cmd.Env = append(os.Environ(), "CI_SELECT_TEST_CHILD=1")
	cmd.Stdin = strings.NewReader("z/old name\x00a/new\x00")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if got := calls.Load(); got != posts || string(out) != output {
		t.Fatalf("got %d requests and %q, want %d and %q", got, out, posts, output)
	}
}
