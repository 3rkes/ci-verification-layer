package wastetestfamily

import (
	"testing"
)

type identity struct {
	producer, display, revision string
}

type attempt struct {
	source  identity
	number  int
	outcome string
	seconds int
}

type report struct {
	passed, failed               int
	flakySeconds, unknownSeconds int
	unknownReason                string
}

// The fictional producers deliberately use different outcome vocabularies.
func classify(target identity, attempts []attempt) report {
	var result report
	var firstFailure int
	for _, a := range attempts {
		if a.source != target {
			continue
		}
		switch {
		case target.producer == "orchard" && a.outcome == "red",
			target.producer == "harbor" && a.outcome == "broken":
			result.failed++
			if a.number == 1 {
				firstFailure = a.seconds
			}
		case target.producer == "orchard" && a.outcome == "green",
			target.producer == "harbor" && a.outcome == "ok":
			result.passed++
		default:
			result.unknownSeconds += a.seconds
			result.unknownReason = "unrecognized producer outcome"
		}
	}
	for _, a := range attempts {
		if a.source == target && a.number == 2 &&
			((target.producer == "orchard" && a.outcome == "green") ||
				(target.producer == "harbor" && a.outcome == "ok")) {
			result.flakySeconds = firstFailure
		}
	}
	if result == (report{}) {
		result.unknownReason = "no matching attempts"
	}
	return result
}

func TestProducerOutcomeIsolation(t *testing.T) {
	orchard := identity{"orchard", "inventory count", "revision-a"}
	harbor := identity{"harbor", "inventory count", "revision-a"}
	earlier := identity{"orchard", "inventory count", "revision-b"}
	for _, tc := range []struct {
		name     string
		attempts []attempt
		target   identity
		want     report
	}{
		{"same producer and revision", []attempt{{orchard, 2, "green", 5}, {orchard, 1, "red", 7}}, orchard, report{passed: 1, failed: 1, flakySeconds: 7}},
		{"foreign vocabulary keeps independent pass", []attempt{{orchard, 1, "broken", 7}, {orchard, 2, "green", 5}}, orchard, report{passed: 1, unknownSeconds: 7, unknownReason: "unrecognized producer outcome"}},
		{"same display without attempts", []attempt{{orchard, 1, "red", 7}, {orchard, 2, "green", 5}}, harbor, report{unknownReason: "no matching attempts"}},
		{"other producer failure cannot pair", []attempt{{harbor, 1, "broken", 7}, {orchard, 2, "green", 5}}, orchard, report{passed: 1}},
		{"other revision failure cannot pair", []attempt{{earlier, 1, "red", 7}, {orchard, 2, "green", 5}}, orchard, report{passed: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := classify(tc.target, tc.attempts); got != tc.want {
				t.Fatalf("report = %+v, want %+v", got, tc.want)
			}
		})
	}
}
