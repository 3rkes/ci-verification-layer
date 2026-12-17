package githubapp

import (
	"context"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestReceiverBinding(t *testing.T) {
	pr := withAction(t, "testdata/pr.json", "synchronize")
	run := withAction(t, "testdata/run.json", "completed")
	a, b := strings.Repeat("a", 40), strings.Repeat("b", 40)
	zero := strings.Repeat("0", 40)
	head := zero[:39] + "1"
	after := func(fields string) string { return `{` + fields + "," + pr[1:] }
	status := func(fields string) string {
		return strings.Replace(run, `"workflow_run":{`, `"workflow_run":{`+fields+",", 1)
	}
	const prefix = `{"version":1,"provider":"github","installation":22,"repository":33,"delivery":"` + delivery + `",`
	prWire := func(sha string) string {
		return prefix + `"kind":"pull_request","action":"synchronize","revision":"` + sha + `","pr":5}`
	}
	runWire := prefix + `"kind":"workflow_run","action":"completed","revision":"` + b + `","run":77,"attempt":2}`
	const pull, workflow = "pull_request", "workflow_run"
	mismatch := after(`"after":"` + b + `"`)
	for _, tc := range []struct {
		name, event, body string
		code              int
		wire              string
	}{
		{"zero PR", pull, strings.Replace(pr, a, zero, 1), 400, ""},
		{"zero run", workflow, strings.Replace(run, b, zero, 1), 400, ""},
		{"different after", pull, mismatch, 400, ""},
		{"null after", pull, after(`"after":null`), 400, ""},
		{"numeric after", pull, after(`"after":1`), 400, ""},
		{"duplicate after", pull, after(`"after":"` + a + `","after":"` + a + `"`), 400, ""},
		{"escaped after", pull, after(`"after":"` + a + `","aft\u0065r":"` + a + `"`), 400, ""},
		{"nonterminal", workflow, status(`"status":"in_progress"`), 400, ""},
		{"null status", workflow, status(`"status":null`), 400, ""},
		{"array status", workflow, status(`"status":["completed"]`), 400, ""},
		{"duplicate status", workflow, status(`"status":"completed","status":"completed"`), 400, ""},
		{"escaped status", workflow, status(`"status":"completed","st\u0061tus":"completed"`), 400, ""},
		{"signature first", pull, mismatch, 401, ""},
		{"without after", pull, pr, 204, prWire(a)},
		{"matching after", pull, after(`"after":"` + a + `"`), 204, prWire(a)},
		{"leading zeros", pull, strings.ReplaceAll(after(`"after":"`+a+`"`), a, head), 204, prWire(head)},
		{"without status", workflow, run, 204, runWire},
		{"completed", workflow, status(`"status":"completed"`), 204, runWire},
		{"unknown action", workflow, strings.Replace(status(`"status":"queued"`), "completed", "requested", 1), 204, ""},
		{"denied", pull, pr, 403, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var scopes []Scope
			var messages []string
			h, err := NewReceiver([]byte(key), func(_ context.Context, scope Scope) bool {
				scopes = append(scopes, scope)
				return tc.code != 403
			}, func(_ context.Context, wire []byte) error {
				messages = append(messages, string(wire))
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			r := signed([]byte(tc.body), tc.event)
			if tc.code == 401 {
				const sig = "X-Hub-Signature-256"
				r.Header.Set(sig, signed([]byte(pr), pull).Header.Get(sig))
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			var wantScopes []Scope
			if tc.code == 204 || tc.code == 403 {
				wantScopes = []Scope{{Provider: "github", Installation: 22, Repository: 33}}
			}
			var wantMessages []string
			if tc.wire != "" {
				wantMessages = []string{tc.wire}
			}
			if w.Code != tc.code || !slices.Equal(scopes, wantScopes) || !slices.Equal(messages, wantMessages) {
				t.Fatalf("got %d %v %q, want %d %v %q", w.Code, scopes, messages, tc.code, wantScopes, wantMessages)
			}
		})
	}
}
