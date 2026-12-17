package main

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestJestFileScopedLiteralNames(t *testing.T) {
	const first = "suite a+b"
	const second = "suite x.y[2]"
	rows := [][]string{
		{"pickB", "b.test.js", second},
		{"skipA", "a.test.js", second},
		{"pickA", "a.test.js", first},
		{"skipB", "b.test.js", first},
	}
	wantArgs := [][]string{
		{"--runTestsByPath", `--testNamePattern=^(?:suite a\+b)$`, "--", "./a.test.js"},
		{"--runTestsByPath", `--testNamePattern=^(?:suite x\.y\[2\])$`, "--", "./b.test.js"},
	}
	wantReasons := map[string]string{"skipA": "unchanged", "skipB": "unaffected"}
	for _, tc := range []struct {
		name      string
		inventory [][]string
	}{
		{"original", rows},
		{"permuted", [][]string{rows[2], rows[3], rows[1], rows[0]}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := format("jest", tc.inventory, decision{
				Tests:   []string{"pickB", "pickA"},
				Reasons: map[string]string{"skipA": "unchanged", "skipB": "unaffected"},
			})
			if got.Full || !reflect.DeepEqual(got.Argv, wantArgs) || !reflect.DeepEqual(got.Reasons, wantReasons) {
				t.Fatalf("got %+v, want selective args %q and reasons %v", got, wantArgs, wantReasons)
			}
			for i, selected := range []string{first, second} {
				args := got.Argv[i]
				pattern := regexp.MustCompile("(?i)" + strings.TrimPrefix(args[1], "--testNamePattern="))
				for _, name := range []string{first, second, "suite aaab", "suite xZy2", "prefix " + selected, selected + " suffix"} {
					if pattern.MatchString(name) != (name == selected) {
						t.Errorf("%s: pattern %q should match only %q, failed for %q", args[3], pattern, selected, name)
					}
				}
			}
		})
	}
}
