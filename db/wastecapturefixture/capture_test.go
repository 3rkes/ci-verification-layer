package wastecapturefixture_test

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"time"

	fixture "github.com/3rkes/ci-verification-layer/db/wastecapturefixture"
)

func data(t *testing.T, name string) ([]byte, fixture.Binding) {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	return b, fixture.Binding{Repo: "synthetic/demo", Start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), End: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), Capture: name, Mode: "standalone"}
}

func TestRoundTrip(t *testing.T) {
	zero, positive := 0, 17
	for _, tc := range []struct {
		name           string
		runs           int
		complete       bool
		minutes, cents *int
	}{
		{"VerifiedEmpty", 0, true, &zero, &zero}, {"PartialEmpty", 0, false, nil, nil},
		{"TimedZeroUnpriced", 2, true, &zero, nil},
		{"VerifiedEmptyUnpriced", 0, true, &zero, nil},
		{"TimedZero", 2, true, &zero, &zero}, {"UnpricedPositiveTime", 1, true, &positive, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, key := data(t, tc.name)
			row, err := fixture.Decode(key, b)
			if err != nil {
				t.Fatal(err)
			}
			want := fixture.Row{Binding: key, WindowExhausted: &tc.complete, Complete: tc.complete, Runs: tc.runs, Minutes: tc.minutes, Cents: tc.cents}
			if !reflect.DeepEqual(row, want) {
				t.Fatalf("decoded %+v, want %+v", row, want)
			}
			out, err := fixture.Encode(key, row)
			if err != nil {
				t.Fatal(err)
			}
			var stored, original map[string]any
			if err := json.Unmarshal(out, &stored); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(b, &original); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(stored, original) {
				t.Fatalf("stored %s, want %s", out, b)
			}
			read, err := fixture.Decode(key, out)
			if err != nil || !reflect.DeepEqual(read, want) {
				t.Fatalf("read %+v: %v", read, err)
			}
		})
	}
}

func TestMissingCoverageCannotRegainComplete(t *testing.T) {
	b, key := data(t, "VerifiedEmpty")
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(b, &fields); err != nil {
		t.Fatal(err)
	}
	delete(fields, "window_exhausted")
	b, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		row, err := fixture.Decode(key, b)
		if err != nil || row.Complete || row.Minutes != nil || row.Cents != nil || row.WindowExhausted != nil {
			t.Fatalf("read %+v: %v", row, err)
		}
		b, err = fixture.Encode(key, row)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestBindingMismatch(t *testing.T) {
	b, key := data(t, "TimedZero")
	row, err := fixture.Decode(key, b)
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*fixture.Binding){
		"Repo":    func(k *fixture.Binding) { k.Repo = "synthetic/other" },
		"Start":   func(k *fixture.Binding) { k.Start = k.Start.Add(time.Hour) },
		"End":     func(k *fixture.Binding) { k.End = k.End.Add(time.Hour) },
		"Capture": func(k *fixture.Binding) { k.Capture = "other" },
		"Mode":    func(k *fixture.Binding) { k.Mode = "shadow" },
	} {
		t.Run(name, func(t *testing.T) {
			other := key
			change(&other)
			if _, err := fixture.Decode(other, b); err == nil {
				t.Fatal("read accepted mismatch")
			}
			if _, err := fixture.Encode(other, row); err == nil {
				t.Fatal("write accepted mismatch")
			}
		})
	}
}
