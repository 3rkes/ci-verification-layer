package wastehistoryfetch_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type countedBody struct {
	io.Reader
	closes int
}

func (b *countedBody) Close() error {
	b.closes++
	return nil
}

type responseBodyTransport func(*http.Request) (*http.Response, error)

func (f responseBodyTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestReaderClosesBodyAfterReadError(t *testing.T) {
	const second = root + "/1/attempts/1/jobs?page=2"
	start := from.Format(time.RFC3339)
	verified := item("1", start)
	pages := map[string]reply{
		root + "?page=1": pg(0, 0, 1, true, []run{{1, 1, "wf", start}}),
		first:            pg(1, 1, 1, false, []history.Job{verified}),
		second:           pg(1, 1, 2, true, []history.Job{item("2", start)}),
	}
	delivered := map[string]*countedBody{}
	rt := responseBodyTransport(func(r *http.Request) (*http.Response, error) {
		path := r.URL.RequestURI()
		page, ok := pages[path]
		if !ok || delivered[path] != nil {
			t.Fatalf("unexpected request %s", path)
		}
		body := &countedBody{Reader: strings.NewReader(page.body)}
		if path == second {
			// Even a complete JSON document is unverified when reading ends in an error.
			body.Reader = io.MultiReader(body.Reader, iotest.ErrReader(fmt.Errorf("injected read error")))
		}
		delivered[path] = body
		return &http.Response{StatusCode: http.StatusOK, Body: body}, nil
	})

	got := history.ListJobAttempts(context.Background(), window, rt, true, limits)
	for path := range pages {
		if body := delivered[path]; body == nil {
			t.Errorf("%s was never delivered", path)
		} else if body.closes != 1 {
			t.Errorf("%s closed %d times, want 1", path, body.closes)
		}
	}
	if got.Complete || got.Reason != "unavailable" {
		t.Errorf("complete=%t reason=%q, want false and unavailable", got.Complete, got.Reason)
	}
	want := history.Observation{Repo: repo, Workflow: "wf", Key: history.Key{Run: 1, Attempt: 1, Job: 1}, Job: verified}
	if len(got.Records) != 1 || got.Records[0] != want {
		t.Errorf("records = %+v, want only %+v", got.Records, want)
	}
}
