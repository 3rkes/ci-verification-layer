package wastereport

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"time"
)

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
	b, err := os.ReadFile("testdata/transcript.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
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
