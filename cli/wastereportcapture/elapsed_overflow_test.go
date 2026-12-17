package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type elapsedReplay struct {
	replay
	end string
}

func (f *elapsedReplay) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := f.replay.RoundTrip(r)
	if err != nil || r.URL.RequestURI() != root+"/1/attempts/2/jobs?page=1" {
		return resp, err
	}
	resp.Body.Close()
	rows := []history.Job{job("1", "2026-11-30T23:59:59Z", f.end)}
	body, err := json.Marshal(page{Repo: repo, Run: 1, Attempt: 2, Page: 1, Final: true, Rows: rows})
	if err != nil {
		return nil, err
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return resp, nil
}

func TestCaptureRejectsElapsedOverflowBeforeWrite(t *testing.T) {
	// One nanosecond beyond the maximum time.Duration.
	f := &elapsedReplay{end: "2319-03-12T23:47:15.854775808Z"}
	var out bytes.Buffer
	err := runCapture(context.Background(), &out, f)
	if err == nil || err.Error() != "capture rejected: elapsed duration overflow" || out.Len() != 0 {
		t.Fatalf("error = %v, wrote %d bytes", err, out.Len())
	}
}

func TestCaptureRepresentableElapsed(t *testing.T) {
	for _, tc := range []struct {
		name, end string
		want      float64
	}{
		{"maximum", "2319-03-12T23:47:15.854775807Z", 9223372036.854775807},
		{"zero", "2026-11-30T23:59:59Z", 0},
		{"fractional", "2026-11-30T23:59:59.125Z", 0.125},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := runCapture(context.Background(), &out, &elapsedReplay{end: tc.end}); err != nil {
				t.Fatal(err)
			}
			var got capture
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.Timed != 2 || got.RetrySeconds != tc.want || got.ObservedSeconds != 61+tc.want {
				t.Fatalf("unexpected totals: %s", out.String())
			}
			for _, row := range got.Executions {
				if row.Attempt == 2 && row.Seconds != nil && *row.Seconds == tc.want {
					return
				}
			}
			t.Fatalf("missing measured retry of %v seconds: %s", tc.want, out.String())
		})
	}
}
