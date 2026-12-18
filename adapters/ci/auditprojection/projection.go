// Package auditprojection projects a synthetic run and one completed job in memory.
package auditprojection

import (
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"time"
)

// Projection identifies a job within a repository, run, attempt and tested revision.
// Runner is linux, windows, macos, self-hosted or unknown. Times are UTC seconds.
type Projection struct {
	RepositoryID, RunID, Attempt, JobID     uint64
	HeadSHA, Runner, StartedAt, CompletedAt string
}

var (
	invalid  = errors.New("invalid audit fixture")
	revision = regexp.MustCompile("^[0-9a-f]{40}$")
)

func number(v any) uint64 {
	n, ok := v.(json.Number)
	if !ok {
		return 0
	}
	id, err := strconv.ParseUint(string(n), 10, 64)
	if err != nil || strconv.FormatUint(id, 10) != string(n) {
		return 0
	}
	return id
}

func runner(v any) string {
	labels, _ := v.([]any)
	result := "unknown"
	for _, label := range labels {
		var category string
		switch label {
		case "ubuntu-latest":
			category = "linux"
		case "windows-latest":
			category = "windows"
		case "macos-latest":
			category = "macos"
		case "self-hosted":
			category = "self-hosted"
		default:
			continue
		}
		if result != "unknown" && result != category {
			return "unknown"
		}
		result = category
	}
	return result
}

// ProjectResponse accepts a synthetic object decoded with json.Decoder.UseNumber.
// The job must match the run exactly. Invalid evidence returns no partial record.
func ProjectResponse(fixture map[string]any) (Projection, error) {
	run, _ := fixture["run"].(map[string]any)
	repo, _ := run["repository"].(map[string]any)
	job, _ := fixture["job"].(map[string]any)
	p := Projection{RepositoryID: number(repo["id"]), RunID: number(run["id"]), Attempt: number(run["run_attempt"]), JobID: number(job["id"])}
	p.HeadSHA, _ = run["head_sha"].(string)
	if p.RepositoryID == 0 || p.RunID == 0 || p.Attempt == 0 || p.JobID == 0 ||
		number(job["run_id"]) != p.RunID || number(job["run_attempt"]) != p.Attempt ||
		!revision.MatchString(p.HeadSHA) || job["head_sha"] != p.HeadSHA {
		return Projection{}, invalid
	}
	const layout = "2006-01-02T15:04:05Z"
	p.StartedAt, _ = job["started_at"].(string)
	p.CompletedAt, _ = job["completed_at"].(string)
	start, e1 := time.Parse(layout, p.StartedAt)
	end, e2 := time.Parse(layout, p.CompletedAt)
	if e1 != nil || e2 != nil || start.Format(layout) != p.StartedAt || end.Format(layout) != p.CompletedAt || end.Before(start) {
		return Projection{}, invalid
	}
	p.Runner = runner(job["labels"])
	return p, nil
}
