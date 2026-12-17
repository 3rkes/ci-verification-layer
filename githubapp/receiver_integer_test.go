package githubapp

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
)

const integerRevision = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

const integerPR = `{"installation":{"id":9007199254740993},"repository":{"id":9007199254740995},
 "action":"opened","pull_request":{"number":9007199254740997,"head":{"sha":"` + integerRevision + `"}}}`

const integerRun = `{"installation":{"id":9007199254740995},"repository":{"id":9007199254740993},
 "action":"completed","workflow_run":{"id":9007199254740997,"run_attempt":9007199254740999,"head_sha":"` + integerRevision + `"}}`

func TestReceiverExactIntegerIDs(t *testing.T) {
	const maxID = 9223372036854775807
	for _, tc := range []struct {
		name, kind, body string
		scope            Scope
		want             string
	}{
		{"distinct PR", "pull_request", integerPR,
			Scope{Provider: "github", Installation: 9007199254740993, Repository: 9007199254740995},
			`{"version":1,"provider":"github","installation":9007199254740993,"repository":9007199254740995,"delivery":"` + delivery + `","kind":"pull_request","action":"opened","revision":"` + integerRevision + `","pr":9007199254740997}`},
		{"distinct run", "workflow_run", integerRun,
			Scope{Provider: "github", Installation: 9007199254740995, Repository: 9007199254740993},
			`{"version":1,"provider":"github","installation":9007199254740995,"repository":9007199254740993,"delivery":"` + delivery + `","kind":"workflow_run","action":"completed","revision":"` + integerRevision + `","run":9007199254740997,"attempt":9007199254740999}`},
		{"maximum PR", "pull_request",
			`{"installation":{"id":9223372036854775807},"repository":{"id":9007199254740993},"action":"opened","pull_request":{"number":9223372036854775807,"head":{"sha":"` + integerRevision + `"}}}`,
			Scope{Provider: "github", Installation: maxID, Repository: 9007199254740993},
			`{"version":1,"provider":"github","installation":9223372036854775807,"repository":9007199254740993,"delivery":"` + delivery + `","kind":"pull_request","action":"opened","revision":"` + integerRevision + `","pr":9223372036854775807}`},
		{"maximum run", "workflow_run",
			`{"installation":{"id":9007199254740993},"repository":{"id":9223372036854775807},"action":"completed","workflow_run":{"id":9223372036854775807,"run_attempt":9223372036854775807,"head_sha":"` + integerRevision + `"}}`,
			Scope{Provider: "github", Installation: 9007199254740993, Repository: maxID},
			`{"version":1,"provider":"github","installation":9007199254740993,"repository":9223372036854775807,"delivery":"` + delivery + `","kind":"workflow_run","action":"completed","revision":"` + integerRevision + `","run":9223372036854775807,"attempt":9223372036854775807}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var authorized, emitted int
			h, err := NewReceiver([]byte(key), func(_ context.Context, got Scope) bool {
				authorized++
				if got != tc.scope {
					t.Errorf("scope = %+v, want %+v", got, tc.scope)
					return false
				}
				return true
			}, func(_ context.Context, wire []byte) error {
				emitted++
				if string(wire) != tc.want {
					t.Errorf("projection = %s, want %s", wire, tc.want)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, signed([]byte(tc.body), tc.kind))
			if w.Code != 204 || authorized != 1 || emitted != 1 {
				t.Fatalf("status %d, authorizations %d, emissions %d", w.Code, authorized, emitted)
			}
		})
	}
}

func TestReceiverInvalidIntegersBeforeAuthorization(t *testing.T) {
	for _, tc := range []struct{ name, kind, body, token string }{
		{"installation", "pull_request", integerPR, "9007199254740993"},
		{"repository", "pull_request", integerPR, "9007199254740995"},
		{"pr", "pull_request", integerPR, "9007199254740997"},
		{"run", "workflow_run", integerRun, "9007199254740997"},
		{"attempt", "workflow_run", integerRun, "9007199254740999"},
	} {
		for _, bad := range []string{"0", "-1", "1.5", "1e2", "9223372036854775808", `"9007199254740993"`, "null"} {
			t.Run(tc.name+"/"+bad, func(t *testing.T) {
				body := strings.Replace(tc.body, tc.token, bad, 1)
				h, err := NewReceiver([]byte(key), func(context.Context, Scope) bool {
					t.Error("unexpected authorization")
					return true
				}, func(context.Context, []byte) error {
					t.Error("unexpected sink call")
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
				w := httptest.NewRecorder()
				h.ServeHTTP(w, signed([]byte(body), tc.kind))
				if w.Code != 400 {
					t.Fatalf("status %d, want 400", w.Code)
				}
			})
		}
	}
}
