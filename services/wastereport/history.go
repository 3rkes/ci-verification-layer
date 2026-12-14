package wastereport

import (
	"context"
	"errors"
	"time"
)

type Request struct {
	Version int       `json:"version"`
	RepoID  string    `json:"repo_id"`
	From    time.Time `json:"from_utc"`
	To      time.Time `json:"to_utc"`
	Cursor  *string   `json:"cursor"`
}
type Page struct {
	Records  []Job     `json:"records"`
	State    string    `json:"state"`
	Cursor   *string   `json:"cursor"`
	Reason   string    `json:"reason"`
	ResumeAt time.Time `json:"resume_at_utc"`
}
type HistoryReader interface {
	ListJobAttempts(context.Context, Request) (Page, error)
}

// Coverage records the last successfully consumed checkpoint for each start window.
type Coverage struct {
	Window        Window  `json:"window"`
	State         string  `json:"state"`
	Reason        string  `json:"reason,omitempty"`
	Checkpoint    *string `json:"checkpoint"`
	DuplicateRows int     `json:"duplicate_rows"`
}

func collect(ctx context.Context, reader HistoryReader, q Request, seen map[JobKey]map[Job]bool) (Coverage, error) {
	c := Coverage{Window: Window{q.From, q.To}, State: "partial", Reason: "budget"}
	bounded, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	visited := map[string]bool{}
	retries := 0
	for call := 0; call < 1000; call++ {
		if ctx.Err() != nil {
			return c, ctx.Err()
		}
		if bounded.Err() != nil {
			return c, nil
		}
		page, err := reader.ListJobAttempts(bounded, q)
		if ctx.Err() != nil {
			return c, ctx.Err()
		}
		if bounded.Err() != nil {
			return c, nil
		}
		if err != nil {
			return c, err
		}
		if len(page.Records) > 100 {
			return c, errors.New("oversized history page")
		}
		switch page.State {
		case "more":
			if page.Cursor == nil || *page.Cursor == "" || page.Reason != "" {
				return c, errors.New("missing next cursor")
			}
		case "complete", "partial":
			if page.Cursor != nil || (page.State == "partial") != (page.Reason != "") {
				return c, errors.New("invalid terminal page")
			}
		case "throttled", "unavailable":
			if len(page.Records) != 0 || page.Reason == "" {
				return c, errors.New("invalid interruption")
			}
			if page.State == "throttled" {
				if page.Reason != "rate_limit" || (page.Cursor == nil) != (q.Cursor == nil) || (q.Cursor != nil && *q.Cursor != *page.Cursor) {
					return c, errors.New("invalid throttle checkpoint")
				}
			} else if page.Cursor != nil {
				return c, errors.New("invalid unavailable checkpoint")
			}
			if retries == 2 || (page.State == "unavailable" && page.Reason != "transient") {
				c.State, c.Reason = page.State, page.Reason
				return c, nil
			}
			delay := time.Second
			if !page.ResumeAt.IsZero() {
				delay = time.Until(page.ResumeAt)
			}
			deadline, _ := bounded.Deadline()
			if call == 999 || delay >= time.Until(deadline) {
				return c, nil
			}
			timer := time.NewTimer(delay)
			select {
			case <-timer.C:
			case <-bounded.Done():
				timer.Stop()
				return c, ctx.Err()
			}
			retries++
			continue
		default:
			return c, errors.New("unknown page state")
		}
		for _, job := range page.Records {
			if job.RepoID != q.RepoID || job.RunID == "" || job.WorkflowID == "" || job.Attempt == "" || job.JobID == "" {
				return c, errors.New("invalid job identity")
			}
			switch job.State {
			case Pending, InProgress, Completed, NotRun, Unknown:
			default:
				return c, errors.New("invalid job status")
			}
			switch job.RunnerClass {
			case "linux", "macos", "windows", "unknown":
			default:
				return c, errors.New("invalid runner category")
			}
			job.StartedAt = job.StartedAt.UTC()
			job.CompletedAt = job.CompletedAt.UTC()
			variants := seen[job.JobKey]
			if variants == nil {
				variants = map[Job]bool{}
				seen[job.JobKey] = variants
			}
			if variants[job] {
				c.DuplicateRows++
			}
			variants[job] = true
		}
		if page.State != "more" {
			c.State, c.Reason = page.State, page.Reason
			return c, nil
		}
		if visited[*page.Cursor] {
			c.Reason = "unstable_listing"
			return c, nil
		}
		visited[*page.Cursor] = true
		q.Cursor = page.Cursor
		c.Checkpoint = q.Cursor
		retries = 0
	}
	return c, nil
}

// Reconcile complementary observations without choosing a winner for contradictory facts.
func reconcile(variants map[Job]bool) (Job, bool) {
	var result Job
	for j := range variants {
		if result.JobID == "" {
			result = j
			continue
		}
		if result.WorkflowID != j.WorkflowID {
			return Job{}, true
		}
		if result.RunnerClass == "unknown" {
			result.RunnerClass = j.RunnerClass
		}
		if j.RunnerClass != "unknown" && result.RunnerClass != j.RunnerClass {
			return Job{}, true
		}
		if result.StartedAt.IsZero() {
			result.StartedAt = j.StartedAt
		}
		if result.CompletedAt.IsZero() {
			result.CompletedAt = j.CompletedAt
		}
		if (!j.StartedAt.IsZero() && result.StartedAt != j.StartedAt) || (!j.CompletedAt.IsZero() && result.CompletedAt != j.CompletedAt) {
			return Job{}, true
		}
		if (result.State == Completed && j.State == NotRun) || (result.State == NotRun && j.State == Completed) {
			return Job{}, true
		}
		if stateRank(j.State) > stateRank(result.State) {
			result.State = j.State
		}
	}
	return result, false
}
func stateRank(s State) int {
	switch s {
	case Completed, NotRun:
		return 3
	case InProgress:
		return 2
	case Pending:
		return 1
	default:
		return 0
	}
}
