package auditprojection

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func fixture(t *testing.T) map[string]any {
	t.Helper()
	data, err := os.ReadFile("testdata/response.json")
	if err != nil {
		t.Fatal(err)
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var f map[string]any
	if d.Decode(&f) != nil {
		t.Fatal("invalid synthetic fixture")
	}
	return f
}

func TestProjectionSentinels(t *testing.T) {
	want := Projection{RepositoryID: 51, RunID: 9007199254740993, Attempt: 2, JobID: 64,
		HeadSHA: "0123456789abcdef0123456789abcdef01234567", Runner: "linux",
		StartedAt: "2026-01-02T03:04:05Z", CompletedAt: "2026-01-02T03:06:07Z"}
	for _, tc := range []struct {
		field string
		value any
	}{
		{"", nil},
		{"run_id", json.Number("9007199254740992")},
		{"run_attempt", json.Number("1")},
		{"head_sha", strings.Repeat("a", 40)},
		{"id", "LOGIN_CANARY"},
		{"id", json.Number("18446744073709551616")},
		{"started_at", "MESSAGE_CANARY"},
		{"completed_at", "2026-01-02T03:06:07ZRAW_CANARY"},
		{"completed_at", "2026-01-02T03:04:04Z"},
	} {
		t.Run("job_"+tc.field, func(t *testing.T) {
			f := fixture(t)
			if tc.field != "" {
				f["job"].(map[string]any)[tc.field] = tc.value
			}
			got, err := ProjectResponse(f)
			data, marshalErr := json.Marshal(got)
			if marshalErr != nil || strings.Contains(string(data)+fmt.Sprintf("%#v %+v", got, err), "_CANARY") {
				t.Fatal("unsafe output or error")
			}
			if tc.field == "" {
				if got != want || err != nil {
					t.Fatal("allowed projection changed")
				}
			} else if got != (Projection{}) || err == nil || err.Error() != "invalid audit fixture" {
				t.Fatal("expected empty projection and fixed error")
			}
		})
	}
}

func TestRunnerCategories(t *testing.T) {
	for _, tc := range []struct {
		labels []any
		want   string
	}{
		{nil, "unknown"},
		{[]any{"ubuntu-latest_CANARY"}, "unknown"},
		{[]any{"self-hosted", "ubuntu-latest"}, "unknown"},
		{[]any{"self-hosted"}, "self-hosted"},
		{[]any{"macos-latest"}, "macos"},
		{[]any{"windows-latest"}, "windows"},
	} {
		f := fixture(t)
		f["job"].(map[string]any)["labels"] = tc.labels
		got, err := ProjectResponse(f)
		if err != nil || got.Runner != tc.want {
			t.Fatal("unexpected runner category")
		}
	}
}
