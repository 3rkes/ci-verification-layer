package main

import (
	"bytes"
	"testing"
)

func checkOutput(t *testing.T, r report, markdown, json string) {
	t.Helper()
	for _, tc := range []struct{ format, want string }{{"markdown", markdown}, {"json", json}} {
		t.Run(tc.format, func(t *testing.T) {
			var buf bytes.Buffer
			if err := render(&buf, tc.format, []report{r}); err != nil {
				t.Fatal(err)
			}
			if buf.String() != tc.want {
				t.Errorf("rendered output differs:\n%s\nwant:\n%s", buf.String(), tc.want)
			}
		})
	}
}

func TestCompletedWithPartialRoster(t *testing.T) {
	checkOutput(t, controls()[0], `## Synthetic invocation partial-roster

- Output generation: completed
- Independent roster: partial
- Capture evidence: partial
- Captured subtotal: 30 runner-seconds across 2 attempts
- Full observed amount: unknown
`, `[
  {
    "synthetic_invocation": "partial-roster",
    "output_generation": "completed",
    "capture_evidence": "partial",
    "independent_roster": "partial",
    "captured_attempts": 2,
    "captured_runner_seconds": 30,
    "full_observed_runner_seconds": null
  }
]
`)
}

func TestCompletedWithConfirmedRoster(t *testing.T) {
	checkOutput(t, controls()[1], `## Synthetic invocation confirmed-roster

- Output generation: completed
- Independent roster: confirmed complete
- Capture evidence: complete
- Captured subtotal: 30 runner-seconds across 2 attempts
- Full observed amount: 30 runner-seconds
`, `[
  {
    "synthetic_invocation": "confirmed-roster",
    "output_generation": "completed",
    "capture_evidence": "complete",
    "independent_roster": "confirmed complete",
    "captured_attempts": 2,
    "captured_runner_seconds": 30,
    "full_observed_runner_seconds": 30
  }
]
`)
}

func TestConfirmedRosterWithDifferentAttempt(t *testing.T) {
	r := evaluate("different-attempt", roster{true, []string{"build/1"}}, map[string]int{"test/1": 12})
	if r.Full != nil || r.Capture != "partial" || r.Roster != "confirmed complete" {
		t.Fatalf("mismatched evidence: %+v", r)
	}
}
