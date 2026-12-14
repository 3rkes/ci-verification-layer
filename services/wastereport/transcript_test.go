package wastereport

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"time"
)

func readHistoryFixture(t *testing.T, name string, dest any) {
	t.Helper()
	b, err := os.ReadFile("../../api/history/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, dest); err != nil {
		t.Fatal(err)
	}
}

func TestDesignTranscript(t *testing.T) {
	var f struct {
		Request Request
		Calls   []struct {
			At     int
			Cursor *string `json:"input_cursor"`
			Result Page
		}
		Origin       time.Time `json:"clock_origin"`
		Alternatives []Page    `json:"alternative_endings"`
	}
	readHistoryFixture(t, "transcript.json", &f)
	w := Window{f.Request.From, f.Request.To}
	rates := &RateTable{Currency: "USD", Version: "synthetic-v1", MicrosPerMinute: map[string]int64{"linux": 8000}}
	for _, ending := range append([]Page{f.Calls[2].Result}, f.Alternatives...) {
		t.Run(ending.State+"/"+ending.Reason, func(t *testing.T) {
			calls := 0
			var earliest time.Time
			reader := testReader(func(_ context.Context, q Request) (Page, error) {
				if calls >= 3 {
					t.Fatal("extra call")
				}
				call := f.Calls[calls]
				calls++
				expected := f.Request
				expected.Cursor = call.Cursor
				if !reflect.DeepEqual(q, expected) {
					t.Fatalf("request %+v, want %+v", q, expected)
				}
				if calls == 2 && ending.State != "complete" {
					return ending, nil
				}
				if calls == 2 {
					// Shift the fixture's minimum retry time onto the test clock.
					earliest = time.Now().Add(call.Result.ResumeAt.Sub(f.Origin.Add(time.Duration(call.At) * time.Second)))
					call.Result.ResumeAt = earliest
				}
				if calls == 3 && time.Now().Before(earliest) {
					t.Fatal("early retry")
				}
				return call.Result, nil
			})
			r, err := Build(context.Background(), reader, f.Request.RepoID, w, rates)
			if err != nil {
				t.Fatal(err)
			}
			if r.Cost.TotalMicros != nil || r.BilledCost != nil || r.TotalsComplete {
				t.Fatalf("unsupported total: %+v", r)
			}
			if ending.State == "complete" {
				if calls != 3 || !r.ListingComplete || r.DuplicateRows != 1 || r.ElapsedNanoseconds != int64(63*time.Second) || r.RoundedJobMinutes != 3 || r.Cost.KnownSubtotalMicros != 24000 || r.UnknownTimingJobs != 2 {
					t.Fatalf("%+v %+v", r, r.Cost)
				}
			} else if calls != 2 || r.ListingComplete || r.Coverage[0].Reason != ending.Reason || r.ElapsedNanoseconds != int64(61*time.Second) || r.Cost.KnownSubtotalMicros != 16000 {
				t.Fatalf("%+v %+v", r, r.Cost)
			}
		})
	}
}

func TestCreatedWindowGap(t *testing.T) {
	var f struct {
		From     time.Time `json:"from_utc"`
		To       time.Time `json:"to_utc"`
		Expected Page      `json:"expected"`
	}
	readHistoryFixture(t, "created-window-gap.json", &f)
	reader := testReader(func(_ context.Context, q Request) (Page, error) {
		want := Request{Version: 1, RepoID: "fixture", From: f.From, To: f.To}
		if !reflect.DeepEqual(q, want) {
			t.Fatalf("request %+v, want %+v", q, want)
		}
		return f.Expected, nil
	})
	rates := &RateTable{Currency: "USD", Version: "synthetic-v1", MicrosPerMinute: map[string]int64{"linux": 8000}}
	r, err := Build(context.Background(), reader, "fixture", Window{f.From, f.To}, rates)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Coverage) != 1 || r.Coverage[0].State != "partial" || r.Coverage[0].Reason != "truncated" ||
		r.ListingComplete || r.TotalsComplete || r.Cost == nil || r.Cost.TotalMicros != nil || r.BilledCost != nil {
		t.Fatalf("empty created-window listing certified a total: %+v", r)
	}
	if len(r.Lines) != 0 || r.MeteredJobs != 0 || r.ElapsedNanoseconds != 0 || r.RoundedJobMinutes != 0 || r.Cost.KnownSubtotalMicros != 0 {
		t.Fatalf("unexpected observations: %+v", r)
	}
}
