package blocks

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type summary struct {
	ExitStatus int
	State      string
	Hits       []string
}

// Only a measured summary can describe an empty hit set.
func observe(profile string, isolated, complete bool, exitStatus int) summary {
	result := summary{ExitStatus: exitStatus}
	if !isolated {
		result.State = "not-isolated"
		return result
	}
	if !complete {
		result.State = "incomplete"
		return result
	}
	lines := strings.Split(strings.TrimSuffix(profile, "\n"), "\n")
	if lines[0] != "mode: set" {
		result.State = "invalid-mode"
		return result
	}
	if len(lines) == 1 {
		result.State = "no-blocks"
		return result
	}
	aliases := map[string]string{"fixture/left.go": "f01", "fixture/right.go": "f02"}
	hits := make(map[string]bool)
	for _, line := range lines[1:] {
		fields := block.FindStringSubmatch(line)
		if fields == nil || !validRange(fields[2:7]) {
			result.State = "malformed"
			return result
		}
		alias, ok := aliases[fields[1]]
		if !ok {
			result.State = "unknown-file"
			return result
		}
		if fields[7] == "1" {
			hits[alias] = true
		}
	}
	result.State = "measured"
	result.Hits = make([]string, 0, len(hits))
	for alias := range hits {
		result.Hits = append(result.Hits, alias)
	}
	sort.Strings(result.Hits)
	return result
}

var block = regexp.MustCompile(`^([^:[:space:]]+):([0-9]+)\.([0-9]+),([0-9]+)\.([0-9]+) ([0-9]+) ([01])$`)

func validRange(fields []string) bool {
	var nums [5]int
	for i, field := range fields {
		n, err := strconv.Atoi(field)
		if err != nil || (i < 4 && n == 0) {
			return false
		}
		nums[i] = n
	}
	return nums[0] < nums[2] || (nums[0] == nums[2] && nums[1] < nums[3])
}
