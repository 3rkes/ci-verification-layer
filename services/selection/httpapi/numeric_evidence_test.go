package httpapi

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestNumericEvidence1452(t *testing.T) {
	body := fixture(t, "request")
	const threshold = 0.8
	check := func(t *testing.T, confidence, cutoff, score float64, wantFull bool) {
		t.Helper()
		d := positive(t)
		d.Confidence = &confidence
		d.Skipped[0].Reason = Reason{Rule: "model_score", Score: &score}
		h := NewHandler(func(context.Context, Request) (Decision, *float64, error) {
			return d, &cutoff, nil
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d: %s", rec.Code, rec.Body)
		}
		var got Decision
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("incomplete decision %q: %v", rec.Body.String(), err)
		}
		fields, ok := readObject(rec.Body.Bytes())
		if !ok || string(fields["full_suite"]) != strconv.FormatBool(wantFull) {
			t.Fatalf("invalid decision envelope: %s", rec.Body)
		}
		if !wantFull {
			if !reflect.DeepEqual(got, d) {
				t.Fatalf("selection changed at cutoff with zero score: %s", rec.Body)
			}
			return
		}
		expectFull(t, got, d.Binding, "invalid_data")
		if _, present := fields["confidence"]; present || got.Selected == nil || got.Skipped == nil || len(got.Selected) != 0 || len(got.Skipped) != 0 {
			t.Fatalf("expected omitted confidence and empty arrays: %s", rec.Body)
		}
	}

	t.Run("equal_cutoff_zero_score", func(t *testing.T) {
		check(t, threshold, threshold, 0, false)
	})
	for name, value := range map[string]float64{"NaN": math.NaN(), "positive_infinity": math.Inf(1), "negative_infinity": math.Inf(-1)} {
		t.Run("confidence/"+name, func(t *testing.T) { check(t, value, threshold, 0, true) })
		t.Run("cutoff/"+name, func(t *testing.T) { check(t, threshold, value, 0, true) })
		t.Run("model_score/"+name, func(t *testing.T) { check(t, threshold, threshold, value, true) })
	}
}
