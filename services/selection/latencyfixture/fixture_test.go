package latencyfixture

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

const (
	repetitions = 20
	deadline    = 3 * time.Second
)

type object = map[string]any

func identity(size int) object {
	return object{"version": "selection.v1", "repo": "fixture/synthetic", "runner": "pytest", "base_sha": strings.Repeat("a", 40), "head_sha": strings.Repeat("b", 40), "inventory_id": fmt.Sprintf("fixture-%d", size)}
}

func response(ids []string) object {
	v := identity(len(ids))
	selected := make([]object, len(ids))
	for i, id := range ids {
		selected[i] = object{"kind": "pytest_nodeid", "test_id": id}
	}
	v["kind"], v["decision_id"], v["full_suite"] = "response", "fixture-decision", false
	v["confidence"], v["selected"], v["skipped"] = 1, selected, []object{}
	return v
}

type fixture struct {
	request  []byte
	expected any
}

func newFixture(t *testing.T, size int) fixture {
	t.Helper()
	ids := make([]string, size)
	for i := range ids {
		ids[i] = fmt.Sprintf("tests/test_fixture.py::test_%04d", i)
	}
	req := identity(size)
	req["kind"], req["inventory"], req["changed_files"] = "request", ids, []object{{"path": "src/fixture.py", "status": "modified"}}
	payload, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	golden, err := json.Marshal(response(ids))
	if err != nil {
		t.Fatal(err)
	}
	var expected any
	if err := json.Unmarshal(golden, &expected); err != nil {
		t.Fatal(err)
	}
	return fixture{payload, expected}
}

type exchange func(*http.Request) (*http.Response, error)

func localExchange(req *http.Request) (*http.Response, error) {
	var input struct{ Inventory []string }
	if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
		return nil, err
	}
	recorder := httptest.NewRecorder()
	recorder.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(recorder).Encode(response(input.Inventory)); err != nil {
		return nil, err
	}
	return recorder.Result(), nil
}

type outcome int

const (
	completed outcome = iota
	failed
	invalid
	timedOut
)

func (f fixture) attempt(ctx context.Context, send exchange) (outcome, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "/v1/select", bytes.NewReader(f.request))
	if err != nil {
		return failed, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := send(req)
	if err != nil {
		return failed, err
	}
	if resp == nil || resp.Body == nil {
		return invalid, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return failed, nil
	}
	const limit = 1 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return failed, err
	}
	var got any
	if len(body) > limit || json.Unmarshal(body, &got) != nil {
		return invalid, nil
	}
	if !uniqueMembers(json.NewDecoder(bytes.NewReader(body))) || !reflect.DeepEqual(got, f.expected) {
		return invalid, nil
	}
	return completed, nil
}

// Scan one value in the original JSON because unmarshaling into a map
// discards earlier occurrences of a key. Token decodes escaped names.
func uniqueMembers(dec *json.Decoder) bool {
	token, err := dec.Token()
	if err != nil {
		return false
	}
	switch token {
	case json.Delim('{'):
		seen := make(map[string]bool)
		for dec.More() {
			key, err := dec.Token()
			name, ok := key.(string)
			if err != nil || !ok || seen[name] {
				return false
			}
			seen[name] = true
			if !uniqueMembers(dec) {
				return false
			}
		}
	case json.Delim('['):
		for dec.More() {
			if !uniqueMembers(dec) {
				return false
			}
		}
	default:
		return true
	}
	_, err = dec.Token()
	return err == nil
}

type report struct {
	Requested, Completed, Failures, Invalid, Timeouts int
	P95                                               time.Duration
}

func (r report) passes() bool {
	return r.Requested == repetitions && r.Completed == r.Requested && r.P95 < time.Second
}

func (f fixture) run(send exchange, now func() time.Time) report {
	var r report
	var samples []time.Duration
	for i := 0; i < repetitions; i++ {
		r.Requested++
		start := now()
		ctx, cancel := context.WithTimeout(context.Background(), deadline)
		result, err := f.attempt(ctx, send)
		elapsed := now().Sub(start)
		if elapsed >= deadline || errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			result = timedOut
		}
		cancel()
		switch result {
		case completed:
			samples = append(samples, elapsed)
		case failed:
			r.Failures++
		case invalid:
			r.Invalid++
		case timedOut:
			r.Timeouts++
		}
	}
	r.Completed = len(samples)
	if r.Completed > 0 {
		sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
		r.P95 = samples[(95*r.Completed+99)/100-1]
	}
	return r
}

func TestLocalSmoke(t *testing.T) {
	for _, size := range []int{16, 256} {
		r := newFixture(t, size).run(localExchange, time.Now)
		t.Logf("synthetic inventory=%d %+v", size, r)
		if !r.passes() {
			t.Errorf("inventory %d failed fixture acceptance", size)
		}
	}
}
