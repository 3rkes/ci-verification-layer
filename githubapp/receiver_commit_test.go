package githubapp

import (
	"strings"
	"testing"
)

func TestCompletedWorkflowCommitBinding(t *testing.T) {
	const head = `"head_sha":"` + integerRevision + `"`
	const id = `"id":"` + integerRevision + `"`
	const commit = `"head_commit":{` + id + `}`
	for _, tc := range []struct {
		name, fields string
		valid        bool
	}{
		{"absent", head, true},
		{"matching", head + `,"head_commit":{` + id + `,"message":"ignored"}`, true},
		{"missing head", commit, false},
		{"duplicate head", head + `,` + head, false},
		{"null commit", head + `,"head_commit":null`, false},
		{"array commit", head + `,"head_commit":[]`, false},
		{"missing id", head + `,"head_commit":{}`, false},
		{"null id", head + `,"head_commit":{"id":null}`, false},
		{"numeric id", head + `,"head_commit":{"id":42}`, false},
		{"short id", head + `,"head_commit":{"id":"aaaa"}`, false},
		{"different id", head + `,` + strings.Replace(commit, integerRevision, strings.Repeat("b", 40), 1), false},
		{"uppercase id", head + `,` + strings.Replace(commit, integerRevision, strings.ToUpper(integerRevision), 1), false},
		{"duplicate commit", head + `,` + commit + `,"head_\u0063ommit":{` + id + `}`, false},
		{"duplicate id", head + `,"head_commit":{` + id + `,"\u0069d":"` + integerRevision + `"}`, false},
		{"matching zero revisions", strings.ReplaceAll(head+`,`+commit, integerRevision, strings.Repeat("0", 40)), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.Replace(integerRun, head, tc.fields, 1)
			got, ok := parseNotification([]byte(body), "workflow_run")
			if ok != tc.valid || (ok && got.Revision != integerRevision) {
				t.Fatalf("revision = %q, valid = %v, want valid = %v", got.Revision, ok, tc.valid)
			}
		})
	}
}
