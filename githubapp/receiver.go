// Package githubapp receives signed GitHub App webhook deliveries.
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
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const maxBody = 4 << 20
const maxProjection = 2048

var guid = regexp.MustCompile("^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$")
var commitSHA = regexp.MustCompile("^[0-9a-f]{40}$")

// Scope names the ordered installation and repository in a provider namespace.
type Scope struct {
	Provider     string
	Installation int64
	Repository   int64
}

type notification struct {
	Version      int    `json:"version"`
	Provider     string `json:"provider"`
	Installation int64  `json:"installation"`
	Repository   int64  `json:"repository"`
	Delivery     string `json:"delivery"`
	Kind         string `json:"kind"`
	Action       string `json:"action"`
	Revision     string `json:"revision"`
	PR           int64  `json:"pr,omitempty"`
	Run          int64  `json:"run,omitempty"`
	Attempt      int64  `json:"attempt,omitempty"`
}

func single(h http.Header, key string) string {
	if values := h.Values(key); len(values) == 1 {
		return values[0]
	}
	return ""
}

// NewReceiver requires an independent scope lookup and an in-process byte sink.
func NewReceiver(secret []byte, authorize func(context.Context, Scope) bool, emit func(context.Context, []byte) error) (http.Handler, error) {
	if len(secret) == 0 || authorize == nil || emit == nil {
		return nil, errors.New("webhook secret, scope authorizer and sink required")
	}
	key := append([]byte(nil), secret...)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			w.WriteHeader(405)
			return
		}
		sig := single(r.Header, "X-Hub-Signature-256")
		if len(sig) != 7+sha256.Size*2 || !strings.HasPrefix(sig, "sha256=") {
			w.WriteHeader(401)
			return
		}
		digest, err := hex.DecodeString(sig[7:])
		if err != nil {
			w.WriteHeader(401)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
		if err != nil {
			var limit *http.MaxBytesError
			if errors.As(err, &limit) {
				w.WriteHeader(413)
			} else {
				w.WriteHeader(400)
			}
			return
		}
		mac := hmac.New(sha256.New, key)
		mac.Write(body)
		if !hmac.Equal(mac.Sum(nil), digest) {
			w.WriteHeader(401)
			return
		}

		delivery := single(r.Header, "X-GitHub-Delivery")
		if !guid.MatchString(delivery) {
			w.WriteHeader(400)
			return
		}
		n, ok := parseNotification(body, single(r.Header, "X-GitHub-Event"))
		if !ok {
			w.WriteHeader(400)
			return
		}
		scope := Scope{Provider: n.Provider, Installation: n.Installation, Repository: n.Repository}
		if !authorize(r.Context(), scope) {
			w.WriteHeader(403)
			return
		}
		if !n.supportedAction() {
			w.WriteHeader(204)
			return
		}
		n.Delivery = strings.ToLower(delivery)
		wire, err := json.Marshal(n)
		if err != nil || len(wire) > maxProjection {
			w.WriteHeader(500)
			return
		}
		if err := emit(r.Context(), wire); err != nil {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(204)
	}), nil
}

func (n notification) supportedAction() bool {
	switch n.Kind {
	case "pull_request":
		return n.Action == "opened" || n.Action == "reopened" || n.Action == "synchronize"
	case "workflow_run":
		return n.Action == "completed"
	}
	return false
}

// fields reads a single object from an already validated document. Comparing
// decoded keys catches escaped spellings before a map can overwrite a member.
func fields(raw json.RawMessage, names ...string) (map[string]json.RawMessage, bool) {
	d := json.NewDecoder(bytes.NewReader(raw))
	open, err := d.Token()
	if err != nil || open != json.Delim('{') {
		return nil, false
	}
	out := make(map[string]json.RawMessage, len(names))
	for d.More() {
		key, err := d.Token()
		name, ok := key.(string)
		if err != nil || !ok {
			return nil, false
		}
		var value json.RawMessage
		if d.Decode(&value) != nil {
			return nil, false
		}
		if slices.Contains(names, name) {
			if _, duplicate := out[name]; duplicate {
				return nil, false
			}
			out[name] = value
		}
	}
	close, err := d.Token()
	return out, err == nil && close == json.Delim('}')
}

func positive(raw json.RawMessage) int64 {
	var n int64
	if json.Unmarshal(raw, &n) != nil || n <= 0 {
		return 0
	}
	return n
}

func stringValue(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return ""
	}
	return s
}

func identity(raw json.RawMessage) int64 {
	obj, ok := fields(raw, "id")
	if !ok {
		return 0
	}
	return positive(obj["id"])
}

func parseNotification(body []byte, event string) (notification, bool) {
	if !utf8.Valid(body) || !json.Valid(body) {
		return notification{}, false
	}
	root, ok := fields(body, "installation", "repository", "action", "number", "pull_request", "workflow_run", "after")
	if !ok {
		return notification{}, false
	}
	n := notification{
		Version:      1,
		Provider:     "github",
		Installation: identity(root["installation"]),
		Repository:   identity(root["repository"]),
		Action:       stringValue(root["action"]),
	}
	if n.Installation == 0 || n.Repository == 0 || n.Action == "" {
		return notification{}, false
	}

	pr, hasPR := root["pull_request"]
	run, hasRun := root["workflow_run"]
	if hasPR == hasRun {
		return notification{}, false
	}
	if hasPR {
		n.Kind = "pull_request"
		if event != n.Kind {
			return notification{}, false
		}
		obj, ok := fields(pr, "number", "head", "base")
		if !ok {
			return notification{}, false
		}
		if raw, present := obj["base"]; present {
			base, ok := fields(raw, "repo")
			if !ok {
				return notification{}, false
			}
			if repo, present := base["repo"]; present && identity(repo) != n.Repository {
				return notification{}, false
			}
		}
		n.PR = positive(obj["number"])
		if n.PR == 0 {
			return notification{}, false
		}
		if number, present := root["number"]; present && positive(number) != n.PR {
			return notification{}, false
		}
		head, ok := fields(obj["head"], "sha")
		if !ok {
			return notification{}, false
		}
		n.Revision = stringValue(head["sha"])
		if after, present := root["after"]; n.Action == "synchronize" && present && stringValue(after) != n.Revision {
			return notification{}, false
		}
	} else {
		n.Kind = "workflow_run"
		if event != n.Kind || root["number"] != nil {
			return notification{}, false
		}
		names := []string{"id", "run_attempt", "head_sha", "status", "repository"}
		if n.Action == "completed" {
			names = append(names, "head_commit")
		}
		obj, ok := fields(run, names...)
		if !ok {
			return notification{}, false
		}
		if repo, present := obj["repository"]; present && identity(repo) != n.Repository {
			return notification{}, false
		}
		n.Run = positive(obj["id"])
		n.Attempt = positive(obj["run_attempt"])
		if n.Run == 0 || n.Attempt == 0 {
			return notification{}, false
		}
		if status, present := obj["status"]; n.Action == "completed" && present && stringValue(status) != "completed" {
			return notification{}, false
		}
		n.Revision = stringValue(obj["head_sha"])
		// Optional commit metadata can only corroborate the authoritative head.
		if raw, present := obj["head_commit"]; present {
			commit, ok := fields(raw, "id")
			if !ok || stringValue(commit["id"]) != n.Revision {
				return notification{}, false
			}
		}
	}
	return n, commitSHA.MatchString(n.Revision) && n.Revision != "0000000000000000000000000000000000000000"
}
