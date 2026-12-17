package main

import (
	"context"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

type boundaryTransport struct {
	body  io.Reader
	calls int
}

func (tr *boundaryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	tr.calls++
	req.Body.Close()
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(tr.body)}, nil
}

func TestChooseIOBoundaries(t *testing.T) {
	const limit = 1 << 20
	const diff = "src/a.py\x00"
	const response = `{"tests":["a"],"confidence":0.9,"full_suite":false,"skip_reasons":{"b":"unchanged"}}`
	narrow := decision{Tests: []string{"a"}, Reasons: map[string]string{"b": "unchanged"}}
	full := decision{Full: true}
	args := []string{"-api", "https://selection.invalid", "-repo", "org/repo",
		"-base", strings.Repeat("a", 40), "-head", strings.Repeat("b", 40),
		"-runner", "pytest", "-min-confidence", "0.8"}

	// Keep these cases serial because the CLI uses the default transport.
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	check := func(t *testing.T, input, body io.Reader, want decision, calls int) {
		t.Helper()
		tr := &boundaryTransport{body: body}
		http.DefaultTransport = tr
		got := chooseWithContext(context.Background(), args, input)
		if tr.calls != calls || !reflect.DeepEqual(got, want) {
			t.Fatalf("got %+v with %d requests, want %+v with %d requests", got, tr.calls, want, calls)
		}
	}

	for _, tc := range []struct {
		name      string
		size      int
		want      decision
		diffCalls int
	}{
		{"below", limit - 1, narrow, 1},
		{"exact", limit, narrow, 1},
		{"over", limit + 1, full, 0},
	} {
		t.Run("diff/"+tc.name, func(t *testing.T) {
			input := strings.Repeat("a", tc.size-1) + "\x00"
			check(t, strings.NewReader(input), strings.NewReader(response), tc.want, tc.diffCalls)
		})
		t.Run("response/"+tc.name, func(t *testing.T) {
			// Trailing whitespace keeps even the oversized JSON valid.
			body := response + strings.Repeat(" ", tc.size-len(response))
			check(t, strings.NewReader(diff), strings.NewReader(body), tc.want, 1)
		})
	}

	failAfter := func(data string) io.Reader {
		return io.MultiReader(strings.NewReader(data), iotest.ErrReader(io.ErrUnexpectedEOF))
	}
	t.Run("diff/error-after-valid-bytes", func(t *testing.T) {
		check(t, failAfter(diff), strings.NewReader(response), full, 0)
	})
	t.Run("response/error-after-valid-bytes", func(t *testing.T) {
		check(t, strings.NewReader(diff), failAfter(response), full, 1)
	})
}
