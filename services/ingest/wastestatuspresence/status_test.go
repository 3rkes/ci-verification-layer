// Package wastestatuspresence exercises fictional normalized evidence in memory.
package wastestatuspresence

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

type jobAttempt struct {
	RepoID       string     `json:"repo_id"`
	WorkflowID   string     `json:"workflow_id"`
	RunID        string     `json:"run_id"`
	RunAttemptID string     `json:"run_attempt_id"`
	JobID        string     `json:"job_id"`
	Status       string     `json:"status"`
	Conclusion   *string    `json:"conclusion,omitempty"`
	StartedAt    *time.Time `json:"started_at"`
	EndedAt      *time.Time `json:"ended_at"`
}

func (j jobAttempt) duration() (time.Duration, bool) {
	if j.Status != "completed" || j.StartedAt == nil || j.EndedAt == nil || j.EndedAt.Before(*j.StartedAt) {
		return 0, false
	}
	return j.EndedAt.Sub(*j.StartedAt), true
}

func checkRoundTrip(t *testing.T, fields string, wantDuration time.Duration, wantMeasured bool) {
	t.Helper()
	input := []byte(`{"repo_id":"sim-repo","workflow_id":"sim-workflow","run_id":"sim-run","run_attempt_id":"sim-attempt-2","started_at":"2025-01-01T12:00:00Z",` + fields + "}")
	var decoded jobAttempt
	if err := json.Unmarshal(input, &decoded); err != nil {
		t.Fatal(err)
	}
	output, err := json.Marshal(decoded)
	if err != nil {
		t.Fatal(err)
	}
	// Compare complete visible records, including absent keys, ignoring key order.
	var want, got map[string]any
	if err := json.Unmarshal(input, &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(output, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip = %s, want %s", output, input)
	}
	d, measured := decoded.duration()
	if d != wantDuration || measured != wantMeasured {
		t.Fatalf("duration = (%v, %t), want (%v, %t)", d, measured, wantDuration, wantMeasured)
	}
}

func TestRunningWithoutConclusion(t *testing.T) {
	checkRoundTrip(t, `"job_id":"sim-running","status":"running","ended_at":null`, 0, false)
}

func TestCompletedWithoutConclusion(t *testing.T) {
	checkRoundTrip(t, `"job_id":"sim-unclassified","status":"completed","ended_at":"2025-01-01T12:00:07Z"`, 7*time.Second, true)
}

func TestCompletedNeutral(t *testing.T) {
	checkRoundTrip(t, `"job_id":"sim-neutral","status":"completed","conclusion":"neutral","ended_at":"2025-01-01T12:00:11Z"`, 11*time.Second, true)
}

func TestMeasuredZero(t *testing.T) {
	checkRoundTrip(t, `"job_id":"sim-zero","status":"completed","ended_at":"2025-01-01T12:00:00Z"`, 0, true)
}
