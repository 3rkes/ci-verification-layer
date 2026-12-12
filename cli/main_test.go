package main

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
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
	const good = `{"tests":["z","a"],"confidence":0.9,"full_suite":false}`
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
	// The fake customer's runner has a fixed local inventory. Only a complete,
	// recognized selected decision may restrict it.
	runFull := func(t *testing.T, output string) {
		t.Helper()
		if output != full {
			t.Fatalf("unexpected instruction %q", output)
		}
		var plan decision
		if err := json.Unmarshal([]byte(output), &plan); err != nil {
			t.Fatal(err)
		}
		var ran []string
		inventory := []string{"a", "middle", "z"}
		if plan.Full {
			for _, id := range inventory {
				ran = append(ran, id)
			}
		} else {
			ran = append(ran, plan.Tests...)
		}
		if !reflect.DeepEqual(ran, inventory) {
			t.Fatalf("runner executed %v", ran)
		}
	}
	for _, tc := range []struct {
		name, body string
		status     int
	}{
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
	if got != `{"full_suite":false,"tests":["a","z"]}`+"\n" {
		t.Fatal(got)
	}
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
