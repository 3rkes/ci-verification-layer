// Package missdetect evaluates a synthetic snapshot of normalized full-run evidence.
package missdetect

import (
	"reflect"
	"regexp"
	"time"
)

type Decision struct {
	Repo string `json:"repo"`
	Head string `json:"head_sha"`
	Runner string `json:"runner"`
	ID string `json:"decision_id"`
	PR int `json:"pr"`
}

type Run struct {
	RunID string `json:"run_id"`
	RunAttempt string `json:"run_attempt_id"`
}

type Key struct {
	Decision
	Run
	Test string `json:"test_id"`
	Attempt int `json:"test_attempt"`
}

// Event carries the normalized payload, including fields relevant to redelivery.
type Event struct {
	Key
	Result, ObservedAt string
	DurationMS int64
	Coverage []string
}

type Report struct {
	Decision
	Run
	Inventory string
	Complete bool
	Events []Event
}

type Attribution struct {
	Status string `json:"status"`
	Commit string `json:"commit_sha,omitempty"`
}

type Miss struct {
	Key
	Version string `json:"version"`
	ObservedAt string `json:"observed_at"`
	Flaky string `json:"flaky_classification"`
	Attribution Attribution `json:"attribution"`
}

type Snapshot struct {
	Decision
	Inventory string
	// Selected is the full decision partition. False means explicitly skipped.
	Selected map[string]bool
	// Runs comes from independent linkage, never from the event stream.
	Runs map[Run]bool
	Complete bool
	Reports []Report
	// Candidates contains only independently supported causal revisions for the exact occurrence.
	Candidates map[Key][]string
	Flaky map[Key]string
}

type Result struct {
	Misses []Miss
	Total *int
	EvaluatedAt time.Time
	Conflicts []Key
}

var revision = regexp.MustCompile("^([0-9a-f]{40}|[0-9a-f]{64})$")

func attribution(revisions []string) Attribution {
	var unique string
	for _, candidate := range revisions {
		if !revision.MatchString(candidate) || (unique != "" && candidate != unique) {
			return Attribution{Status: "pending"}
		}
		unique = candidate
	}
	if unique == "" {
		return Attribution{Status: "pending"}
	}
	return Attribution{Status: "attributed", Commit: unique}
}

// Detect evaluates one immutable decision and all supplied reports in delivery order.
// The caller supplies schema-validated metadata and an injected evaluation clock.
func Detect(s Snapshot, now func() time.Time) Result {
	result := Result{EvaluatedAt: now().UTC()}
	if s.Repo == "" || !revision.MatchString(s.Head) || s.Runner == "" || s.PR < 1 ||
		s.ID == "" || s.Inventory == "" || s.Selected == nil {
		return result
	}
	complete := s.Complete && len(s.Runs) > 0
	executed := make(map[Run]map[string]bool)
	seen := make(map[Key]Event)
	for _, report := range s.Reports {
		if report.Decision != s.Decision || report.Inventory != s.Inventory ||
			report.RunID == "" || report.RunAttempt == "" || !s.Runs[report.Run] {
			complete = false
			continue
		}
		if !report.Complete {
			complete = false
		}
		if executed[report.Run] == nil {
			executed[report.Run] = make(map[string]bool)
		}
		for _, e := range report.Events {
			selected, known := s.Selected[e.Test]
			if e.Decision != report.Decision || e.Run != report.Run || !known || e.Test == "" || e.Attempt < 1 {
				complete = false
				continue
			}
			if original, ok := seen[e.Key]; ok {
				if !reflect.DeepEqual(original, e) {
					complete = false
					result.Conflicts = append(result.Conflicts, e.Key)
				}
				continue
			}
			seen[e.Key] = e
			switch e.Result {
			case "skipped":
				continue
			case "passed", "failed", "error":
				executed[e.Run][e.Test] = true
			default:
				complete = false
				continue
			}
			if selected || e.Result == "passed" {
				continue
			}
			class := s.Flaky[e.Key]
			if class != "flaky" && class != "non_flaky" {
				class = "unknown"
			}
			result.Misses = append(result.Misses, Miss{Key: e.Key, Version: "miss.v1",
				ObservedAt: e.ObservedAt, Flaky: class, Attribution: attribution(s.Candidates[e.Key])})
		}
	}
	for run := range s.Runs {
		if executed[run] == nil || len(executed[run]) != len(s.Selected) {
			complete = false
		}
	}
	if complete {
		total := len(result.Misses)
		result.Total = &total
	}
	return result
}
