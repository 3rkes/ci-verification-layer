package main

import (
	"bytes"
	"encoding/json"
	"encoding/pem"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Start the real CLI entry point in a child process, including its stdio and exit status.
func TestMain(m *testing.M) {
	if os.Getenv("CI_SELECT_TEST_CHILD") == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestCIHandoff(t *testing.T) {
	const good = `{"tests":["z","a"],"confidence":0.9,"full_suite":false,"skip_reasons":{"middle":"unchanged"}}`
	const full = `{"full_suite":true}` + "\n"
	base, head := strings.Repeat("a", 40), strings.Repeat("b", 40)
	requests := make(chan request, 1)
	call := func(t *testing.T, endpoint, threshold, diff string, extra ...string) string {
		t.Helper()
		args := []string{"-api", endpoint, "-repo", "org/repo", "-base", base, "-head", head, "-runner", "pytest"}
		if threshold != "" {
			args = append(args, "-min-confidence", threshold)
		}
		cmd := exec.Command(os.Args[0], append(args, extra...)...)
		cmd.Env = append(os.Environ(), "CI_SELECT_TEST_CHILD=1")
		cmd.Stdin = strings.NewReader(diff)
		b, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	inventory := []string{"a", "middle", "z"}
	// The fake caller owns the inventory and records every omission before selecting.
	run := func(output string) ([]string, map[string]string) {
		var plan decision
		if json.Unmarshal([]byte(output), &plan) != nil || plan.Full || len(plan.Tests) == 0 {
			return inventory, nil
		}
		selected := map[string]bool{}
		for _, id := range plan.Tests {
			selected[id] = true
		}
		if len(selected)+len(plan.Reasons) != len(inventory) {
			return inventory, nil
		}
		for _, id := range inventory {
			_, skipped := plan.Reasons[id]
			if selected[id] == skipped || (skipped && strings.TrimSpace(plan.Reasons[id]) == "") {
				return inventory, nil
			}
		}
		stored := map[string]string{}
		for id, reason := range plan.Reasons {
			stored[id] = reason
		}
		return plan.Tests, stored
	}
	runFull := func(t *testing.T, output string) {
		t.Helper()
		ran, stored := run(output)
		if output != full || !reflect.DeepEqual(ran, inventory) || stored != nil {
			t.Fatalf("unexpected fallback %q, ran %v, stored %v", output, ran, stored)
		}
	}
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"missing-reasons", strings.Replace(good, `,"skip_reasons":{"middle":"unchanged"}`, "", 1), 200},
		{"null-reasons", strings.Replace(good, `{"middle":"unchanged"}`, "null", 1), 200},
		{"blank-reason", strings.Replace(good, "unchanged", "  ", 1), 200},
		{"invalid-reason", strings.Replace(good, `"unchanged"`, "42", 1), 200},
		{"duplicate-reason", strings.Replace(good, `"unchanged"`, `"x","middle":"y"`, 1), 200},
		{"unsafe-reason-key", strings.Replace(good, "middle", "-opt", 1), 200},
		{"selected-and-skipped", strings.Replace(good, "middle", "z", 1), 200},
		{"explicit", `{"full_suite":true}`, 200}, {"contradictory", strings.Replace(good, "false", "true", 1), 200},
		{"server", good, 503}, {"client", good, 400}, {"no-content", "", 204}, {"malformed", "{", 200},
		{"trailing", good + " {}", 200}, {"duplicate", strings.Replace(good, "0.9", `0.1,"confidence":1`, 1), 200},
		{"no-confidence", `{"full_suite":false,"tests":["a"]}`, 200}, {"null-confidence", strings.Replace(good, "0.9", "null", 1), 200},
		{"type", strings.Replace(good, "0.9", `"0.9"`, 1), 200}, {"range", strings.Replace(good, "0.9", "1.1", 1), 200}, {"low", strings.Replace(good, "0.9", "0.89", 1), 200},
		{"empty", strings.Replace(good, `"z","a"`, "", 1), 200}, {"unsafe", strings.Replace(good, `"z"`, `"-k"`, 1), 200},
		{"repeated-id", strings.Replace(good, `"z"`, `"a"`, 1), 200}, {"missing-flag", strings.Replace(good, `,"full_suite":false`, "", 1), 200},
		{"unknown", strings.Replace(good, "confidence", "Confidence", 1), 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.status); w.Write([]byte(tc.body)) }))
			defer s.Close()
			runFull(t, call(t, s.URL, "0.9", "a.go\x00"))
		})
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q request
		if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(r.Body).Decode(&q) != nil {
			http.Error(w, "bad request", 400)
			return
		}
		select {
		case requests <- q:
		default:
		}
		w.Write([]byte(good))
	}))
	defer s.Close()
	got := call(t, s.URL, "0.9", "old name\x00new name\x00")
	if got != `{"full_suite":false,"tests":["a","z"],"skip_reasons":{"middle":"unchanged"}}`+"\n" {
		t.Fatal(got)
	}
	ran, stored := run(got)
	if !reflect.DeepEqual(ran, []string{"a", "z"}) || !reflect.DeepEqual(stored, map[string]string{"middle": "unchanged"}) {
		t.Fatal(ran, stored)
	}
	incomplete := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strings.Replace(good, "middle", "unknown", 1)))
	}))
	defer incomplete.Close()
	partial := call(t, incomplete.URL, "0.9", "x\x00")
	ran, stored = run(partial)
	if partial == full || !reflect.DeepEqual(ran, inventory) || stored != nil {
		t.Fatal(partial, ran, stored)
	}
	t.Run("endpoint-policy", func(t *testing.T) {
		tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(good)) }))
		defer tlsServer.Close()
		cert := filepath.Join(t.TempDir(), "ca.pem")
		if err := os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: tlsServer.Certificate().Raw}), 0600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("SSL_CERT_FILE", cert)
		if secure := call(t, tlsServer.URL, "0.9", "x\x00"); secure != got {
			t.Fatal(secure)
		}
		// A proxy would return a valid selection if cleartext metadata left the CLI.
		t.Setenv("HTTP_PROXY", s.URL)
		t.Setenv("NO_PROXY", "")
		runFull(t, call(t, "http://selection.example.invalid", "0.9", "x\x00"))
	})
	want := request{"org/repo", base, head, []string{"old name", "new name"}, "pytest"}
	if q := <-requests; !reflect.DeepEqual(q, want) {
		t.Fatalf("sent %#v", q)
	}
	redirect := httptest.NewServer(http.RedirectHandler(s.URL, 307))
	defer redirect.Close()
	runFull(t, call(t, redirect.URL, "0.9", "x\x00"))
	for _, v := range []string{"", "0", "NaN", "1.1"} {
		runFull(t, call(t, s.URL, v, "x\x00"))
	}
	for _, diff := range []string{"", "truncated", "\x00", "../x\x00"} {
		runFull(t, call(t, s.URL, "0.9", diff))
	}
	runFull(t, call(t, s.URL, "0.9", "x\x00", "-head", "bad"))
	if len(requests) != 0 {
		t.Fatal("unexpected API request")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := l.Addr().String()
	l.Close()
	runFull(t, call(t, "http://"+address, "0.9", "x\x00"))
	for _, stage := range []string{"headers", "body"} {
		t.Run("deadline-"+stage, func(t *testing.T) {
			t.Parallel()
			slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if stage == "body" {
					w.WriteHeader(200)
					w.Write(bytes.TrimSuffix([]byte(good), []byte("}")))
					w.(http.Flusher).Flush()
				}
				select {
				case <-r.Context().Done():
				case <-time.After(8 * time.Second):
				}
			}))
			defer slow.Close()
			start := time.Now()
			runFull(t, call(t, slow.URL, "0.9", "x\x00"))
			if elapsed := time.Since(start); elapsed < 2900*time.Millisecond || elapsed > 6*time.Second {
				t.Fatalf("elapsed %s", elapsed)
			}
		})
	}
}
