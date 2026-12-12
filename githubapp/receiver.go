// Package githubapp receives signed GitHub App webhook deliveries.
package githubapp

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
)

const maxBody = 4 << 20

var guid = regexp.MustCompile("^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$")
var commitSHA = regexp.MustCompile("^[0-9a-f]{40}$")

// Observation is a local callback value. Only the matching event's IDs are set.
type Observation struct {
	Delivery, Event, HeadSHA                                  string
	InstallationID, RepositoryID, PRNumber, RunID, RunAttempt int64
}

func single(h http.Header, key string) string {
	if values := h.Values(key); len(values) == 1 {
		return values[0]
	}
	return ""
}

// NewReceiver constructs the HTTP entry point with an in-process callback.
func NewReceiver(secret []byte, observe func(context.Context, Observation) error) (http.Handler, error) {
	if len(secret) == 0 || observe == nil {
		return nil, errors.New("webhook secret and callback required")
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
		event := single(r.Header, "X-GitHub-Event")
		if event != "pull_request" && event != "workflow_run" {
			w.WriteHeader(400)
			return
		}
		delivery := single(r.Header, "X-GitHub-Delivery")
		if !guid.MatchString(delivery) {
			w.WriteHeader(400)
			return
		}
		o, ok := project(body, event)
		if !ok {
			w.WriteHeader(400)
			return
		}
		o.Delivery = delivery
		if err := observe(r.Context(), o); err != nil {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(204)
	}), nil
}

func project(body []byte, event string) (Observation, bool) {
	type identity struct{ ID int64 }
	var p struct {
		Installation, Repository identity
		PullRequest              *struct {
			Number int64
			Head   struct{ SHA string }
		} `json:"pull_request"`
		Run *struct {
			ID      int64
			Attempt int64  `json:"run_attempt"`
			SHA     string `json:"head_sha"`
		} `json:"workflow_run"`
	}
	if json.Unmarshal(body, &p) != nil || p.Installation.ID <= 0 || p.Repository.ID <= 0 {
		return Observation{}, false
	}
	o := Observation{Event: event, InstallationID: p.Installation.ID, RepositoryID: p.Repository.ID}
	switch event {
	case "pull_request":
		if p.PullRequest == nil || p.Run != nil || p.PullRequest.Number <= 0 {
			return Observation{}, false
		}
		o.PRNumber, o.HeadSHA = p.PullRequest.Number, p.PullRequest.Head.SHA
	case "workflow_run":
		if p.Run == nil || p.PullRequest != nil || p.Run.ID <= 0 || p.Run.Attempt <= 0 {
			return Observation{}, false
		}
		o.RunID, o.RunAttempt, o.HeadSHA = p.Run.ID, p.Run.Attempt, p.Run.SHA
	}
	return o, commitSHA.MatchString(o.HeadSHA)
}
