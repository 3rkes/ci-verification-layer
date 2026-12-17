package githubapp

import (
	"context"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestReceiverTargetRepository(t *testing.T) {
	const prefix = `{"version":1,"provider":"github","installation":22,"repository":33,"delivery":"` + delivery + `",`
	const match = `{"id":33,"full_name":"ignored/target"}`
	for _, event := range []struct {
		kind, body, field, escaped, wire string
	}{
		{
			"pull_request", withAction(t, "testdata/pr.json", "opened"), `"repo"`, `"rep\u006f"`,
			prefix + `"kind":"pull_request","action":"opened","revision":"` + strings.Repeat("a", 40) + `","pr":5}`,
		},
		{
			"workflow_run", withAction(t, "testdata/run.json", "completed"), `"repository"`, `"reposit\u006fry"`,
			prefix + `"kind":"workflow_run","action":"completed","revision":"` + strings.Repeat("b", 40) + `","run":77,"attempt":2}`,
		},
	} {
		t.Run(event.kind, func(t *testing.T) {
			insert := func(body, object, members string) string {
				t.Helper()
				start := `"` + object + `":{`
				if strings.Count(body, start) != 1 {
					t.Fatalf("expected one %s object", object)
				}
				return strings.Replace(body, start, start+members+",", 1)
			}
			fork := event.body
			if event.kind == "pull_request" {
				fork = insert(fork, "head", `"repo":{"id":99}`)
			} else {
				fork = insert(fork, event.kind, `"head_repository":{"id":99}`)
			}
			target := func(members string) string {
				if event.kind == "pull_request" {
					members = `"base":{` + members + "}"
				}
				return insert(fork, event.kind, members)
			}
			check := func(name, body string, code int) {
				t.Run(name, func(t *testing.T) {
					var scopes []Scope
					var messages []string
					h, err := NewReceiver([]byte(key), func(_ context.Context, scope Scope) bool {
						scopes = append(scopes, scope)
						return code != 403
					}, func(_ context.Context, wire []byte) error {
						messages = append(messages, string(wire))
						return nil
					})
					if err != nil {
						t.Fatal(err)
					}
					r := signed([]byte(body), event.kind)
					if code == 401 {
						const sig = "X-Hub-Signature-256"
						r.Header.Set(sig, signed([]byte(event.body), event.kind).Header.Get(sig))
					}
					w := httptest.NewRecorder()
					h.ServeHTTP(w, r)
					var wantScopes []Scope
					if code == 204 || code == 403 {
						wantScopes = []Scope{{Provider: "github", Installation: 22, Repository: 33}}
					}
					var wantMessages []string
					if code == 204 {
						wantMessages = []string{event.wire}
					}
					if w.Code != code || w.Body.Len() != 0 || !slices.Equal(scopes, wantScopes) || !slices.Equal(messages, wantMessages) {
						t.Fatalf("got %d %q %v %q, want %d empty %v %q", w.Code, w.Body, scopes, messages, code, wantScopes, wantMessages)
					}
				})
			}

			member := event.field + ":" + match
			check("minimal", event.body, 204)
			check("fork only", fork, 204)
			check("matching fork target", target(member), 204)
			check("denied", target(member), 403)
			check("bad signature", target(event.field+`:{"id":99}`), 401)
			check("duplicate target", target(member+","+member), 400)
			check("escaped duplicate target", target(member+","+event.escaped+":"+match), 400)
			for _, tc := range []struct{ name, repo string }{
				{"conflict", `{"id":99}`},
				{"null", "null"},
				{"array", "[]"},
				{"scalar", "33"},
				{"missing id", "{}"},
				{"null id", `{"id":null}`},
				{"string id", `{"id":"33"}`},
				{"zero id", `{"id":0}`},
				{"negative id", `{"id":-33}`},
				{"fractional id", `{"id":33.1}`},
				{"overflow id", `{"id":9223372036854775808}`},
				{"duplicate id", `{"id":33,"id":33}`},
				{"escaped duplicate id", `{"id":33,"i\u0064":33}`},
			} {
				check(tc.name, target(event.field+":"+tc.repo), 400)
			}
			if event.kind == "pull_request" {
				check("base without repo", target(`"ref":"ignored"`), 204)
				check("null base", insert(fork, event.kind, `"base":null`), 400)
				check("invalid base", insert(fork, event.kind, `"base":[]`), 400)
				check("duplicate base", insert(fork, event.kind, `"base":{},"base":{}`), 400)
				check("escaped duplicate base", insert(fork, event.kind, `"base":{},"bas\u0065":{}`), 400)
			}
		})
	}
}
