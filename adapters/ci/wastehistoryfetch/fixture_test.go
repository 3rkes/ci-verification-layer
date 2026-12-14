package wastehistoryfetch_test

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

const repo = "fixture/one"
const root = "/repos/" + repo + "/actions/runs"
const host = "history.invalid"

type run struct {
	ID, Attempts      int
	Workflow, Created string
}
type reply struct {
	status int
	body   string
}
type transport map[string]reply

func (t transport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method != "GET" || r.URL.Scheme != "https" || r.URL.Host != host || r.URL.User != nil || len(r.Header) != 0 || r.Body != nil {
		return nil, fmt.Errorf("scope")
	}
	if _, ok := r.Context().Deadline(); !ok {
		return nil, fmt.Errorf("missing deadline")
	}
	v, ok := t[r.URL.RequestURI()]
	if !ok {
		return nil, fmt.Errorf("missing page")
	}
	return &http.Response{StatusCode: v.status, Body: io.NopCloser(strings.NewReader(v.body))}, nil
}
