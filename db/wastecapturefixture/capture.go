// Package wastecapturefixture models a synthetic standalone waste capture in JSON.
package wastecapturefixture

import (
	"encoding/json"
	"errors"
	"time"
)

type Binding struct {
	Repo    string    `json:"repo"`
	Start   time.Time `json:"window_start"`
	End     time.Time `json:"window_end"`
	Capture string    `json:"capture"`
	Mode    string    `json:"mode"`
}

type Row struct {
	Binding Binding `json:"binding"`
	// A nil pointer represents a legacy row without explicit window coverage.
	WindowExhausted *bool `json:"window_exhausted,omitempty"`
	Complete        bool  `json:"complete"`
	Runs            int   `json:"observed_runs"`
	Minutes         *int  `json:"full_minutes"`
	Cents           *int  `json:"full_estimated_cents"`
}

func checked(expected Binding, row Row) (Row, error) {
	if expected.Repo == "" || expected.Capture == "" || expected.Mode != "standalone" ||
		expected.Start.IsZero() || !expected.Start.Before(expected.End) ||
		row.Binding.Repo != expected.Repo || row.Binding.Capture != expected.Capture ||
		row.Binding.Mode != expected.Mode || !row.Binding.Start.Equal(expected.Start) ||
		!row.Binding.End.Equal(expected.End) {
		return Row{}, errors.New("invalid or mismatched capture binding")
	}
	if row.Runs < 0 {
		return Row{}, errors.New("negative observed runs")
	}
	if row.WindowExhausted == nil || !*row.WindowExhausted || !row.Complete {
		row.Complete = false
		row.Minutes = nil
		row.Cents = nil
		return row, nil
	}
	if row.Minutes == nil || *row.Minutes < 0 || (row.Cents != nil && *row.Cents < 0) {
		return Row{}, errors.New("invalid full totals")
	}
	if row.Runs == 0 && *row.Minutes != 0 {
		return Row{}, errors.New("time without runs")
	}
	if *row.Minutes == 0 && row.Cents != nil && *row.Cents != 0 {
		return Row{}, errors.New("nonzero estimate for zero time")
	}
	return row, nil
}

// Encode verifies the independently supplied capture key before serializing.
func Encode(expected Binding, row Row) ([]byte, error) {
	row, err := checked(expected, row)
	if err != nil {
		return nil, err
	}
	return json.Marshal(row)
}

// Decode checks stored identity and coverage before exposing full totals.
func Decode(expected Binding, data []byte) (Row, error) {
	var row Row
	if err := json.Unmarshal(data, &row); err != nil {
		return Row{}, err
	}
	return checked(expected, row)
}
