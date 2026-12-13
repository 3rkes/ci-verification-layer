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

func withAction(t *testing.T, file, action string) string {
	t.Helper()
	raw := string(fixture(t, file))
	if !strings.HasPrefix(raw, "{") {
		t.Fatal("expected object fixture")
	}
	return `{"action":"` + action + `",` + raw[1:]
}

func allowed(_ context.Context, scope Scope) bool {
	return scope == (Scope{Provider: "github", Installation: 22, Repository: 33})
}

func TestDelivery(t *testing.T) {
	for _, tc := range []struct {
		file, kind, action, revision, subject string
	}{
		{"testdata/pr.json", "pull_request", "opened", strings.Repeat("a", 40), `"pr":5`},
		{"testdata/pr.json", "pull_request", "reopened", strings.Repeat("a", 40), `"pr":5`},
		{"testdata/pr.json", "pull_request", "synchronize", strings.Repeat("a", 40), `"pr":5`},
		{"testdata/run.json", "workflow_run", "completed", strings.Repeat("b", 40), `"run":77,"attempt":2`},
	} {
		t.Run(tc.action, func(t *testing.T) {
			body := withAction(t, tc.file, tc.action)
			want := `{"version":1,"provider":"github","installation":22,"repository":33,"delivery":"` +
				delivery + `","kind":"` + tc.kind + `","action":"` + tc.action +
				`","revision":"` + tc.revision + `",` + tc.subject + `}`
			var messages []string
			h, err := NewReceiver([]byte(key), allowed, func(_ context.Context, wire []byte) error {
				if len(wire) > 2048 {
					t.Fatalf("oversized projection: %d", len(wire))
				}
				messages = append(messages, string(wire))
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range []string{delivery, strings.ToUpper(delivery)} {
				r := signed([]byte(body), tc.kind)
				r.Header.Set("X-GitHub-Delivery", id)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				if w.Code != 204 {
					t.Fatalf("status %d", w.Code)
				}
			}
			// Exact bytes exclude the raw payload, execution claims and totals.
			if !reflect.DeepEqual(messages, []string{want, want}) {
				t.Fatalf("unexpected projections %q", messages)
			}
		})
	}
}

func TestFailure(t *testing.T) {
	body := withAction(t, "testdata/pr.json", "opened")
	sig := "X-Hub-Signature-256"
	for _, tc := range []struct {
		name   string
		status int
		modify func(*http.Request)
	}{
		{"missing signature", 401, func(r *http.Request) { r.Header.Del(sig) }},
		{"malformed signature", 401, func(r *http.Request) { r.Header.Set(sig, "sha256="+strings.Repeat("g", 64)) }},
		{"wrong signature", 401, func(r *http.Request) { r.Header.Set(sig, "sha256="+strings.Repeat("0", 64)) }},
		{"duplicate signature", 401, func(r *http.Request) { r.Header.Add(sig, r.Header.Get(sig)) }},
		{"altered body", 401, func(r *http.Request) { r.Body = io.NopCloser(strings.NewReader(body + " ")) }},
		{"unsigned invalid UTF-8", 401, func(r *http.Request) { r.Body = io.NopCloser(strings.NewReader("\xff")) }},
		{"unsupported event", 400, func(r *http.Request) { r.Header.Set("X-GitHub-Event", "push") }},
		{"mismatched event", 400, func(r *http.Request) { r.Header.Set("X-GitHub-Event", "workflow_run") }},
		{"duplicate event", 400, func(r *http.Request) { r.Header.Add("X-GitHub-Event", "pull_request") }},
		{"missing delivery", 400, func(r *http.Request) { r.Header.Del("X-GitHub-Delivery") }},
		{"invalid delivery", 400, func(r *http.Request) { r.Header.Set("X-GitHub-Delivery", delivery+"0") }},
		{"duplicate delivery", 400, func(r *http.Request) { r.Header.Add("X-GitHub-Delivery", delivery) }},
		{"oversize", 413, func(r *http.Request) { r.Body = io.NopCloser(bytes.NewReader(make([]byte, maxBody+1))) }},
		{"read error", 400, func(r *http.Request) { r.Body = io.NopCloser(iotest.ErrReader(io.ErrUnexpectedEOF)) }},
		{"method", 405, func(r *http.Request) { r.Method = "GET" }},
		{"malformed JSON", 400, func(r *http.Request) { *r = *signed([]byte("{"), "pull_request") }},
		{"sink", 503, func(r *http.Request) {}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			authCalls, sinkCalls := 0, 0
			h, err := NewReceiver([]byte(key), func(ctx context.Context, s Scope) bool {
				authCalls++
				return allowed(ctx, s)
			}, func(context.Context, []byte) error {
				sinkCalls++
				return errors.New("private synthetic error")
			})
			if err != nil {
				t.Fatal(err)
			}
			r := signed([]byte(body), "pull_request")
			tc.modify(r)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			wantCalls := 0
			if tc.name == "sink" {
				wantCalls = 1
			}
			if w.Code != tc.status || authCalls != wantCalls || sinkCalls != wantCalls || w.Body.Len() != 0 {
				t.Fatalf("status %d, auth %d, sink %d, response bytes %d", w.Code, authCalls, sinkCalls, w.Body.Len())
			}
		})
	}
}

func TestSignedDeliveriesWithoutProjection(t *testing.T) {
	pr := withAction(t, "testdata/pr.json", "opened")
	run := withAction(t, "testdata/run.json", "completed")
	for _, tc := range []struct {
		name, body, event, before, after string
		status                           int
	}{
		{"invalid UTF-8 in ignored text", pr, "pull_request", "ignored synthetic text", "synthetic\xff", 400},
		{"trailing document", pr, "pull_request", `"action":"opened"`, `"action":"opened"}{"x":0`, 400},
		{"missing action", pr, "pull_request", `"action":`, `"other":`, 400},
		{"null action", pr, "pull_request", `"opened"`, `null`, 400},
		{"empty action", pr, "pull_request", `"opened"`, `""`, 400},
		{"unknown PR action", pr, "pull_request", `"opened"`, `"closed"`, 204},
		{"unknown run action", run, "workflow_run", `"completed"`, `"requested"`, 204},
		{"wrong kind for action", run, "workflow_run", `"completed"`, `"opened"`, 204},
		{"duplicate action", pr, "pull_request", `"action":`, `"acti\u006fn":"closed","action":`, 400},
		{"duplicate installation ID", pr, "pull_request", `"id":22`, `"id":99,"id":22`, 400},
		{"repeated PR subject", pr, "pull_request", `"pull_request":`, `"pull\u005frequest":null,"pull_request":`, 400},
		{"repeated run subject", run, "workflow_run", `"workflow_run":`, `"workflow_run":{},"workflow_run":`, 400},
		{"duplicate PR number", pr, "pull_request", `"number":5`, `"number":5,"number":5`, 400},
		{"duplicate run attempt", run, "workflow_run", `"run_attempt":`, `"run_attempt":1,"run_attempt":`, 400},
		{"duplicate revision", pr, "pull_request", `"sha":`, `"sha":null,"sha":`, 400},
		{"both subjects", pr, "pull_request", `"action":`, `"workflow_run":{},"action":`, 400},
		{"null opposite subject", run, "workflow_run", `"action":`, `"pull_request":null,"action":`, 400},
		{"no subject", pr, "pull_request", `"pull_request":`, `"other":`, 400},
		{"different PR number", pr, "pull_request", `"action":`, `"number":6,"action":`, 400},
		{"PR number on run", run, "workflow_run", `"action":`, `"number":null,"action":`, 400},
		{"missing installation", pr, "pull_request", `"installation":`, `"other":`, 400},
		{"missing repository ID", pr, "pull_request", `"id":33`, `"other":33`, 400},
		{"missing PR number", pr, "pull_request", `"number":5`, `"other":5`, 400},
		{"missing run ID", run, "workflow_run", `"id":77`, `"other":77`, 400},
		{"missing attempt", run, "workflow_run", `"run_attempt":`, `"other":`, 400},
		{"missing revision", pr, "pull_request", `"sha":`, `"other":`, 400},
		{"uppercase revision", run, "workflow_run", `"head_sha":"b`, `"head_sha":"B`, 400},
		{"overflow", pr, "pull_request", `"id":33`, `"id":9223372036854775808`, 400},
		{"swapped scope", pr, "pull_request", `"repository":{"id":33},"installation":{"id":22}`, `"repository":{"id":22},"installation":{"id":33}`, 403},
		{"unauthorized repository", run, "workflow_run", `"id":33`, `"id":34`, 403},
		{"unknown action outside scope", withAction(t, "testdata/pr.json", "closed"), "pull_request", `"id":33`, `"id":34`, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if strings.Count(tc.body, tc.before) != 1 {
				t.Fatal("mutation must match exactly once")
			}
			raw := strings.Replace(tc.body, tc.before, tc.after, 1)
			authCalls := 0
			h, err := NewReceiver([]byte(key), func(ctx context.Context, s Scope) bool {
				authCalls++
				return allowed(ctx, s)
			}, func(context.Context, []byte) error {
				t.Fatal("declined delivery reached sink")
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, signed([]byte(raw), tc.event))
			wantAuth := 0
			if tc.status == 403 || tc.status == 204 {
				wantAuth = 1
			}
			if w.Code != tc.status || authCalls != wantAuth || w.Body.Len() != 0 {
				t.Fatalf("status %d, want %d; auth calls %d, want %d; response bytes %d",
					w.Code, tc.status, authCalls, wantAuth, w.Body.Len())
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
