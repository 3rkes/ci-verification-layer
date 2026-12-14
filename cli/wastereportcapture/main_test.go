package main

import (
	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
	"testing"
)

func TestMeasuredZeroAndUnmeasured(t *testing.T) {
	row := history.Observation{Job: job("1", start, start)}
	s, err := seconds(row)
	if err != nil || s == nil || *s != 0 {
		t.Fatal(s, err)
	}
	row.Job.End = ""
	s, err = seconds(row)
	if err != nil || s != nil {
		t.Fatal(s, err)
	}
}
