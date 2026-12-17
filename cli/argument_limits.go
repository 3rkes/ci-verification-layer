package main

import "encoding/json"

// These conservative CLI budgets do not guarantee a particular host's limits.
const (
	maxArgumentBytes   = 64 << 10
	maxInvocationBytes = 256 << 10
)

// MarshalJSON checks the final grouped and escaped arguments before handing
// off any part of the plan. Each argument needs a terminating byte.
func (d decision) MarshalJSON() ([]byte, error) {
	type wire decision
	for _, argv := range d.Argv {
		remaining := maxInvocationBytes
		for _, arg := range argv {
			if len(arg) >= maxArgumentBytes || len(arg) >= remaining {
				return json.Marshal(wire{Full: true})
			}
			remaining -= len(arg) + 1
		}
	}
	return json.Marshal(wire(d))
}
