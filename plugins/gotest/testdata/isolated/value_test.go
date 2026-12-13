package isolated

import (
	"os"
	"testing"
)

func TestExact(t *testing.T) {
	if value() != 7 {
		t.Fail()
	}
}

func TestExactPrefix(t *testing.T) {
	if other() != 8 {
		t.Fail()
	}
}

func TestEmpty(t *testing.T) {}

func TestMeasurementFailure(t *testing.T) {
	if testing.CoverMode() != "" {
		t.Fatal("synthetic measurement failure")
	}
}

func TestNativeFailure(t *testing.T) {
	if os.Getenv("GOTEST_FIXTURE_FAIL") == "1" {
		t.Fatal("synthetic native failure")
	}
}
