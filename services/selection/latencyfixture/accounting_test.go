package latencyfixture

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestAccounting(t *testing.T) {
	f := newFixture(t, 16)
	for _, tc := range []struct {
		name string
		want report
		pass bool
	}{
		{"success", report{20, 20, 0, 0, 0, 19 * time.Millisecond}, true},
		{"slow", report{20, 20, 0, 0, 0, time.Second}, false},
		{"transport", report{20, 19, 1, 0, 0, 19 * time.Millisecond}, false},
		{"status", report{20, 19, 1, 0, 0, 19 * time.Millisecond}, false},
		{"malformed", report{20, 19, 0, 1, 0, 19 * time.Millisecond}, false},
		{"wrong envelope", report{20, 19, 0, 1, 0, 19 * time.Millisecond}, false},
		{"late success", report{20, 19, 0, 0, 1, 19 * time.Millisecond}, false},
		{"all timeout", report{20, 0, 0, 0, 20, 0}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clock := time.Unix(1, 0)
			calls := 0
			send := func(req *http.Request) (*http.Response, error) {
				calls++
				// Deliver the slowest observation first to exercise sorting.
				duration := time.Duration(21-calls) * time.Millisecond
				if tc.name == "slow" && calls <= 2 {
					duration = time.Second
				}
				if tc.name == "all timeout" {
					return nil, context.DeadlineExceeded
				}
				if calls == 1 {
					switch tc.name {
					case "transport":
						return nil, errors.New("synthetic failure")
					case "late success":
						duration = deadline
					case "status":
						return &http.Response{StatusCode: 503, Body: http.NoBody}, nil
					case "malformed", "wrong envelope":
						body := "{"
						if tc.name == "wrong envelope" {
							body = "{}"
						}
						return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
					}
				}
				clock = clock.Add(duration)
				return localExchange(req)
			}
			got := f.run(send, func() time.Time { return clock })
			if got != tc.want || calls != repetitions || got.passes() != tc.pass {
				t.Fatalf("got %+v (%d calls, pass %t), want %+v (pass %t)", got, calls, got.passes(), tc.want, tc.pass)
			}
		})
	}
}
