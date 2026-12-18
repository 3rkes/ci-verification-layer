package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestPinnedHistory(t *testing.T) {
	fixture, err := os.ReadFile("testdata/pinned.json")
	if err != nil {
		t.Fatal(err)
	}
	two := int64(2)
	for _, tc := range []struct {
		name   string
		claims []row
	}{
		{"PinnedWithoutAllocations", nil},
		{"BothRevisionsAbsent", []row{{attempt: attempt{execution: execution{
			Repository: "r", Run: "old", Attempt: 2, Job: "build",
		}}, Seconds: &two}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var doc input
			if err := json.Unmarshal(fixture, &doc); err != nil {
				t.Fatal(err)
			}
			doc.Allocations = tc.claims
			data, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			var output bytes.Buffer
			if err := report(bytes.NewReader(data), &output); err != nil {
				t.Fatal(err)
			}
			assertSummary(t, output.Bytes(), map[string]any{
				"measured_subset": map[string]int{
					"observed_seconds": 63, "assigned_seconds": 0,
					"unassigned_seconds": 63, "unassigned_retry_seconds": 2,
				},
				"timed_jobs": 2, "untimed_jobs": 2,
			})
		})
	}
}

func TestUnassignedSummary(t *testing.T) {
	fixture, err := os.ReadFile("testdata/allocation-controls.json")
	if err != nil {
		t.Fatal(err)
	}
	retry := map[string]any{"repository": "demo", "tested_revision": "rev-a", "run": "r1", "attempt": 2, "job": "j2", "name": "unit", "seconds": 2}
	for _, tc := range []struct {
		name        string
		allocations []map[string]any
		assigned    int
	}{
		{"DifferentExactRetrySameAliases", []map[string]any{{"repository": "demo", "tested_revision": "rev-a", "run": "r2", "attempt": 2, "job": "j2", "name": "unit", "seconds": 2}}, 0},
		{"ForeignTestedRevision", []map[string]any{{"repository": "demo", "tested_revision": "rev-b", "run": "r1", "attempt": 2, "job": "j2", "name": "unit", "seconds": 2}}, 0},
		{"ExactSecondAttempt", []map[string]any{retry}, 2},
		{"PartialMeasuredAmount", []map[string]any{{"repository": "demo", "tested_revision": "rev-a", "run": "r1", "attempt": 2, "job": "j2", "seconds": 1}}, 1},
		{"DuplicateClaims", []map[string]any{retry, retry}, 0},
		{"AliasOnly", []map[string]any{{"name": "unit", "seconds": 2}}, 0},
		{"ExcessAllocation", []map[string]any{{"repository": "demo", "tested_revision": "rev-a", "run": "r1", "attempt": 2, "job": "j2", "seconds": 3}}, 0},
		{"AllocatedUntimedJob", []map[string]any{{"repository": "demo", "tested_revision": "rev-a", "run": "r1", "attempt": 1, "job": "j3", "seconds": 7}}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var doc map[string]any
			if err := json.Unmarshal(fixture, &doc); err != nil {
				t.Fatal(err)
			}
			if tc.allocations != nil {
				doc["allocations"] = tc.allocations
			}
			data, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			var output bytes.Buffer
			if err := report(bytes.NewReader(data), &output); err != nil {
				t.Fatal(err)
			}
			assertSummary(t, output.Bytes(), map[string]any{
				"measured_subset": map[string]any{
					"observed_seconds": 63, "assigned_seconds": tc.assigned,
					"unassigned_seconds": 63 - tc.assigned, "unassigned_retry_seconds": 2 - tc.assigned,
				},
				"timed_jobs": 2, "untimed_jobs": 1,
			})
		})
	}
}

func assertSummary(t *testing.T, data []byte, want map[string]any) {
	t.Helper()
	var got map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&got); err != nil {
		t.Fatal(err)
	}
	actual, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, expected) {
		t.Fatalf("got %s, want %s", actual, expected)
	}
}

func TestAllDurationsUnknown(t *testing.T) {
	const job = `"repository":"demo","tested_revision":"rev-a","run":"r1","attempt":1,"job":"j1"`
	for _, tc := range []struct {
		name     string
		duration string
		measured any
		untimed  int
	}{
		{"UnknownDespiteAllocation", "", nil, 1},
		{"VerifiedMeasuredZero", `,"seconds":0`, map[string]int{
			"observed_seconds": 0, "assigned_seconds": 0, "unassigned_seconds": 0, "unassigned_retry_seconds": 0,
		}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := `{"jobs":[{` + job + tc.duration + `}],"allocations":[{` + job + `,"seconds":2}]}`
			var output bytes.Buffer
			if err := report(strings.NewReader(doc), &output); err != nil {
				t.Fatal(err)
			}
			assertSummary(t, output.Bytes(), map[string]any{"measured_subset": tc.measured, "timed_jobs": 1 - tc.untimed, "untimed_jobs": tc.untimed})
		})
	}
}

func TestAmbiguousRetryAttemptInput(t *testing.T) {
	const identity = `"repository":"private-repo","run":"private-run","job":"private-job","tested_revision":"private-rev",`
	const original = `{` + identity + `"attempt":1,"seconds":61}`
	const retry = `{` + identity + `"attempt":2,"seconds":2}`
	const jobs = `{"jobs":[` + original + `,` + retry + `]`

	for _, key := range []string{`"attempt"`, `"att\u0065mpt"`, `"AtTeMpT"`} {
		for _, fields := range []string{
			`"attempt":1,` + key + `:2`,
			key + `:2,"attempt":1`,
		} {
			ambiguous := `{` + identity + fields + `,"seconds":2}`
			for kind, doc := range map[string]string{
				"job":        `{"jobs":[` + ambiguous + `]}`,
				"allocation": jobs + `,"allocations":[` + ambiguous + `]}`,
			} {
				var output bytes.Buffer
				err := report(strings.NewReader(doc), &output)
				if err == nil || output.Len() != 0 || strings.Contains(err.Error(), "private-") {
					t.Errorf("%s with %s: expected a redacted error and no output", kind, fields)
				}
			}
		}
	}

	for assigned, doc := range map[int]string{
		0: jobs + `}`,
		2: jobs + `,"allocations":[` + retry + `]}`,
	} {
		var output bytes.Buffer
		if err := report(strings.NewReader(doc), &output); err != nil {
			t.Fatal(err)
		}
		assertSummary(t, output.Bytes(), map[string]any{
			"measured_subset": map[string]int{
				"observed_seconds": 63, "assigned_seconds": assigned,
				"unassigned_seconds": 63 - assigned, "unassigned_retry_seconds": 2 - assigned,
			},
			"timed_jobs": 2, "untimed_jobs": 0,
		})
	}
}

func TestAmbiguousSecondsRejected(t *testing.T) {
	const retry = `{"repository":"private-repo","run":"private-run","job":"private-job","tested_revision":"private-rev","attempt":2`
	const measured = retry + `,"seconds":9}`
	for _, fields := range []string{
		`"seconds":9,"seconds":0`,
		`"seconds":0,"seconds":9`,
		`"seconds":null,"seconds":9`,
		`"seconds":9,"seconds":null`,
		`"seconds":4,"seconds":4`,
		`"seconds":4,"SeCoNdS":9`,
		`"sec\u006fnds":9,"seconds":4`,
	} {
		ambiguous := retry + `,` + fields + `}`
		for kind, doc := range map[string]string{
			"job":        `{"jobs":[` + ambiguous + `]}`,
			"allocation": `{"jobs":[` + measured + `],"allocations":[` + ambiguous + `]}`,
		} {
			var output bytes.Buffer
			err := report(strings.NewReader(doc), &output)
			if err == nil || err.Error() != "expected a JSON object with a jobs array" || output.Len() != 0 {
				t.Errorf("%s with %s: expected a generic error and no output", kind, fields)
			}
		}
	}

	for _, tc := range []struct {
		name     string
		job      string
		timed    int
		measured any
	}{
		{"Omitted", retry + `}`, 0, nil},
		{"Null", retry + `,"seconds":null}`, 0, nil},
		{"Zero", retry + `,"seconds":0}`, 1, map[string]int{
			"observed_seconds": 0, "assigned_seconds": 0, "unassigned_seconds": 0, "unassigned_retry_seconds": 0,
		}},
		{"PartialRetry", measured, 1, map[string]int{
			"observed_seconds": 9, "assigned_seconds": 4, "unassigned_seconds": 5, "unassigned_retry_seconds": 5,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := `{"jobs":[` + tc.job + `],"allocations":[` + retry + `,"seconds":4}]}`
			var output bytes.Buffer
			if err := report(strings.NewReader(doc), &output); err != nil {
				t.Fatal(err)
			}
			assertSummary(t, output.Bytes(), map[string]any{
				"measured_subset": tc.measured, "timed_jobs": tc.timed, "untimed_jobs": 1 - tc.timed,
			})
		})
	}
}

func TestAmbiguousAccountingArraysRejected(t *testing.T) {
	const rows = `[{"repository":"demo","run":"r","job":"j","tested_revision":"rev","attempt":1,"seconds":9}]`
	for _, tc := range []struct {
		prefix string
		key    string
		alias  string
	}{
		{`{`, `"jobs"`, `"j\u006fbs"`},
		{`{`, `"jobs"`, `"JOBS"`},
		{`{`, `"jobs"`, `"jobs"`},
		{`{"jobs":` + rows + `,`, `"allocations"`, `"alloc\u0061tions"`},
		{`{"jobs":` + rows + `,`, `"allocations"`, `"ALLOCATIONS"`},
		{`{"jobs":` + rows + `,`, `"allocations"`, `"allocations"`},
	} {
		full, empty := tc.key+`:`+rows, tc.alias+`:[]`
		for _, fields := range []string{full + "," + empty, empty + "," + full} {
			var output bytes.Buffer
			err := report(strings.NewReader(tc.prefix+fields+"}"), &output)
			if err == nil || err.Error() != "expected a JSON object with a jobs array" || output.Len() != 0 {
				t.Errorf("%s: expected the fixed diagnostic and no output", fields)
			}
		}
	}

	for _, tc := range []struct {
		jobs     string
		timed    int
		measured any
	}{
		{"[]", 0, nil},
		{rows, 1, map[string]int{
			"observed_seconds": 9, "assigned_seconds": 0, "unassigned_seconds": 9, "unassigned_retry_seconds": 0,
		}},
	} {
		var output bytes.Buffer
		if err := report(strings.NewReader(`{"jobs":`+tc.jobs+`}`), &output); err != nil {
			t.Fatal(err)
		}
		assertSummary(t, output.Bytes(), map[string]any{
			"measured_subset": tc.measured, "timed_jobs": tc.timed, "untimed_jobs": 0,
		})
	}
}
