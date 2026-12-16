package wastecapturereadback

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type execution struct {
	Repo, Workflow, Start, DurationReason string
	Run, Attempt, Job                     int
	Seconds                               json.RawMessage
}

type artifact struct {
	Executions                    []execution
	ObservedSeconds, RetrySeconds int
	FullSeconds                   json.RawMessage
	Complete                      bool
	Reason                        string
}

func verify(data []byte) error {
	var a artifact
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	// #283 transcript afed28c20367ec4b3e35a30bf7068bef6f284b97,
	// translated to the numeric keys used by wastereportcapture.
	type key struct{ attempt, job int }
	type timing struct{ start, reason, seconds string }
	const start = "2026-11-01T00:00:00Z"
	remaining := map[key]timing{
		{1, 1}: {start, "", "61"},
		{1, 2}: {start, "", "null"},
		{1, 3}: {start, "invalid_interval", "null"},
		{2, 1}: {"2026-11-30T23:59:59Z", "", "2"},
	}
	observed, retry := 0, 0
	for _, e := range a.Executions {
		k := key{e.Attempt, e.Job}
		want, ok := remaining[k]
		if !ok || e.Repo != "fixture/one" || e.Workflow != "wf" || e.Run != 1 {
			return fmt.Errorf("duplicate or unexpected execution %+v", e)
		}
		delete(remaining, k)
		if got := (timing{e.Start, e.DurationReason, string(e.Seconds)}); got != want {
			return fmt.Errorf("%+v timing %+v, want %+v", k, got, want)
		}
		if string(e.Seconds) == "null" {
			continue
		}
		var seconds int
		if err := json.Unmarshal(e.Seconds, &seconds); err != nil {
			return err
		}
		observed += seconds
		if e.Attempt > 1 {
			retry += seconds
		}
	}
	if len(remaining) != 0 {
		return fmt.Errorf("missing executions %v", remaining)
	}
	if observed != 63 || retry != 2 || a.ObservedSeconds != observed || a.RetrySeconds != retry {
		return fmt.Errorf("observed/retry computed %d/%d, reported %d/%d", observed, retry, a.ObservedSeconds, a.RetrySeconds)
	}
	if a.Complete || a.Reason != "invalid_interval" || string(a.FullSeconds) != "null" {
		return fmt.Errorf("expected incomplete capture with unknown full duration, got complete=%t reason=%q full=%s", a.Complete, a.Reason, a.FullSeconds)
	}
	return nil
}

func TestCaptureArtifactReadback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "capture.json")
	out, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = "../wastereportcapture"
	cmd.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local", "GOWORK=off")
	cmd.Stdout, cmd.Stderr = out, os.Stderr
	runErr := cmd.Run()
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	if runErr != nil {
		t.Fatal(runErr)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := verify(data); err != nil {
		t.Fatal(err)
	}

	var a artifact
	if err := json.Unmarshal(data, &a); err != nil {
		t.Fatal(err)
	}
	var first, retry int
	for i, e := range a.Executions {
		if e.Job == 1 && e.Attempt == 1 {
			first = i
		}
		if e.Attempt == 2 {
			retry = i
		}
	}
	for name, mutate := range map[string]func(*artifact){
		"swapped retry identity": func(b *artifact) {
			rows := b.Executions
			rows[first].Attempt, rows[retry].Attempt = rows[retry].Attempt, rows[first].Attempt
		},
		"duplicate execution": func(b *artifact) { b.Executions = append(b.Executions, b.Executions[first]) },
		"invented full total": func(b *artifact) { b.FullSeconds = json.RawMessage("63") },
	} {
		b := a
		b.Executions = append([]execution(nil), a.Executions...)
		mutate(&b)
		bad, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}
		if verify(bad) == nil {
			t.Errorf("accepted %s", name)
		}
	}
}
