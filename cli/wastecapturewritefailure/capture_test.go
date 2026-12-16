//go:build linux

package wastecapturewritefailure

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
)

func TestCaptureWriteFailure(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "capture")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", binary, ".")
	build.Dir = "../wastereportcapture"
	build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOPROXY=off", "GOTOOLCHAIN=local", "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build capture: %v\n%s", err, out)
	}

	run := func(stdout *os.File) (string, error) {
		t.Helper()
		cmd := exec.Command(binary)
		cmd.Dir = dir
		cmd.Env = []string{"GITHUB_TOKEN=INERT_CAPTURE_TEST_SENTINEL"}
		var stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = stdout, &stderr
		err := cmd.Run()
		if closeErr := stdout.Close(); closeErr != nil {
			t.Fatal(closeErr)
		}
		return stderr.String(), err
	}

	full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	diagnostic, err := run(full)
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() <= 0 || diagnostic != "write /dev/stdout: "+syscall.ENOSPC.Error()+"\n" {
		t.Errorf("want nonzero exit and only stdout ENOSPC, got %v, stderr %q", err, diagnostic)
	}

	dest, err := os.CreateTemp(dir, "artifact-*.json")
	if err != nil {
		t.Fatal(err)
	}
	if diagnostic, err := run(dest); err != nil || diagnostic != "" {
		t.Fatalf("fresh capture: %v, stderr %q", err, diagnostic)
	}
	data, err := os.ReadFile(dest.Name())
	if err != nil {
		t.Fatal(err)
	}
	// Unmarshal rejects trailing artifacts. The pinned transcript has an
	// invalid interval, so a fully written artifact still reports incomplete timing.
	var got, want any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unexpected capture: %s", data)
	}
}

const expected = `{
 "Complete":false, "Reason":"invalid_interval", "ReaderCalls":4, "FakeCalls":4,
 "Deliveries":5, "Timed":2, "Priced":0, "ObservedSeconds":63, "RetrySeconds":2,
 "FullSeconds":null, "ActualBill":null,
 "Executions":[
  {"Repo":"fixture/one","Workflow":"wf","Run":1,"Attempt":1,"Job":1,"Start":"2026-11-01T00:00:00Z","Seconds":61,"DurationReason":""},
  {"Repo":"fixture/one","Workflow":"wf","Run":1,"Attempt":1,"Job":2,"Start":"2026-11-01T00:00:00Z","Seconds":null,"DurationReason":""},
  {"Repo":"fixture/one","Workflow":"wf","Run":1,"Attempt":1,"Job":3,"Start":"2026-11-01T00:00:00Z","Seconds":null,"DurationReason":"invalid_interval"},
  {"Repo":"fixture/one","Workflow":"wf","Run":1,"Attempt":2,"Job":1,"Start":"2026-11-30T23:59:59Z","Seconds":2,"DurationReason":""}
 ]
}`
