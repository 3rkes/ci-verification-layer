package githubapp

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

const delivery = "01234567-89ab-cdef-0123-456789abcdef"
const key = "local synthetic fixture"

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func signed(body []byte, event string) *http.Request {
	r := httptest.NewRequest("POST", "/webhook", bytes.NewReader(body))
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write(body)
	r.Header.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	r.Header.Set("X-GitHub-Delivery", delivery)
	r.Header.Set("X-GitHub-Event", event)
	return r
}

func TestDelivery(t *testing.T) {
	for _, tc := range []struct {
		file string
		want Observation
	}{
		{"testdata/pr.json", Observation{Delivery: delivery, Event: "pull_request", InstallationID: 22, RepositoryID: 33, PRNumber: 5, HeadSHA: strings.Repeat("a", 40)}},
		{"testdata/run.json", Observation{Delivery: delivery, Event: "workflow_run", InstallationID: 22, RepositoryID: 33, RunID: 77, RunAttempt: 2, HeadSHA: strings.Repeat("b", 40)}},
	} {
		t.Run(tc.want.Event, func(t *testing.T) {
			calls := 0
			h, err := NewReceiver([]byte(key), func(_ context.Context, got Observation) error {
				calls++
				if got != tc.want {
					t.Errorf("unexpected observation %+v", got)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, signed(fixture(t, tc.file), tc.want.Event))
			if calls != 1 || w.Code != 204 {
				t.Fatalf("calls %d status %d", calls, w.Code)
			}
		})
	}
}

func TestFailure(t *testing.T) {
	body := fixture(t, "testdata/pr.json")
	sig := "X-Hub-Signature-256"
	for _, tc := range []struct {
		name   string
		status int
		modify func(*http.Request)
	}{
		{"missing", 401, func(r *http.Request) { r.Header.Del(sig) }},
		{"malformed", 401, func(r *http.Request) { r.Header.Set(sig, "sha256="+strings.Repeat("g", 64)) }},
		{"wrong", 401, func(r *http.Request) { r.Header.Set(sig, "sha256="+strings.Repeat("0", 64)) }},
		{"duplicate", 401, func(r *http.Request) { r.Header.Add(sig, r.Header.Get(sig)) }},
		{"altered", 401, func(r *http.Request) { r.Body = io.NopCloser(strings.NewReader(string(body) + " ")) }},
		{"unsupported", 400, func(r *http.Request) { r.Header.Set("X-GitHub-Event", "push") }},
		{"mismatched event", 400, func(r *http.Request) { r.Header.Set("X-GitHub-Event", "workflow_run") }},
		{"missing delivery", 400, func(r *http.Request) { r.Header.Del("X-GitHub-Delivery") }},
		{"oversize", 413, func(r *http.Request) { r.Body = io.NopCloser(bytes.NewReader(make([]byte, maxBody+1))) }},
		{"read error", 400, func(r *http.Request) { r.Body = io.NopCloser(iotest.ErrReader(io.ErrUnexpectedEOF)) }},
		{"method", 405, func(r *http.Request) { r.Method = "GET" }},
		{"malformed JSON", 400, func(r *http.Request) { *r = *signed([]byte("{"), "pull_request") }},
		{"missing attempt", 400, func(r *http.Request) {
			*r = *signed(bytes.ReplaceAll(fixture(t, "testdata/run.json"), []byte("run_attempt"), []byte("other")), "workflow_run")
		}},
		{"sink", 503, func(r *http.Request) {}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			h, err := NewReceiver([]byte(key), func(context.Context, Observation) error { calls++; return errors.New("private synthetic error") })
			if err != nil {
				t.Fatal(err)
			}
			r := signed(body, "pull_request")
			tc.modify(r)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			wantCalls := 0
			if tc.name == "sink" {
				wantCalls = 1
			}
			if w.Code != tc.status || calls != wantCalls || w.Body.Len() != 0 {
				t.Fatalf("status %d, calls %d, response bytes %d", w.Code, calls, w.Body.Len())
			}
		})
	}
}

func TestManifestScope(t *testing.T) {
	var m struct {
		Permissions map[string]string `json:"default_permissions"`
		Events      []string          `json:"default_events"`
	}
	if err := json.Unmarshal(fixture(t, "manifest.json"), &m); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m.Permissions, map[string]string{"pull_requests": "read", "actions": "read", "checks": "write"}) || !reflect.DeepEqual(m.Events, []string{"pull_request", "workflow_run"}) {
		t.Fatal("manifest scope changed")
	}
}
