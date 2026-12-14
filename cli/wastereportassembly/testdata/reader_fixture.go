// Offline bridge for the pinned synthetic transcript.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	reader "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type fixture struct {
	From, To string
	Pages    map[string]json.RawMessage
}
type transport map[string]json.RawMessage

func (t transport) RoundTrip(r *http.Request) (*http.Response, error) {
	key := r.URL.RequestURI()
	data, ok := t[key]
	if !ok || r.Method != "GET" || r.URL.Host != "history.invalid" {
		return nil, fmt.Errorf("unexpected fixture request %s", key)
	}
	delete(t, key)
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data))}, nil
}
func main() {
	var f fixture
	if err := json.NewDecoder(os.Stdin).Decode(&f); err != nil {
		panic(err)
	}
	from, err := time.Parse(time.RFC3339, f.From)
	if err != nil {
		panic(err)
	}
	to, err := time.Parse(time.RFC3339, f.To)
	if err != nil {
		panic(err)
	}
	result := reader.ListJobAttempts(context.Background(), reader.Query{Repo: "fixture/one", From: from, To: to}, transport(f.Pages), true, reader.Budget{Requests: 10, Pages: 5, Elapsed: time.Minute})
	if len(f.Pages) != 0 {
		panic("unconsumed fixture pages")
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		panic(err)
	}
}
