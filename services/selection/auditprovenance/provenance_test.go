package auditprovenance

import (
	"encoding/json"
	"testing"
)

func TestProvenancePrecedence(t *testing.T) {
	const (
		unknown    = `{"version":1,"status":"unknown","reason":"no_evidence"}`
		clue       = `{"version":1,"status":"clue_only","reason":"branch_clue"}`
		confirmed  = `{"version":1,"status":"confirmed","reason":"explicit_confirmation"}`
		unassigned = `{"version":1,"status":"unassigned","reason":"conflict"}`
	)
	for _, tc := range []struct {
		name    string
		signals []signal
		want    string
	}{
		{"empty", nil, unknown},
		{"missing", []signal{missing}, unknown},
		{"branch", []signal{branchClue, missing}, clue},
		{"explicit", []signal{explicitConfirmation}, confirmed},
		{"explicit over branch", []signal{explicitConfirmation, branchClue, missing}, confirmed},
		{"conflict", []signal{conflict}, unassigned},
		{"conflict over branch", []signal{conflict, branchClue}, unassigned},
		{"conflict over confirmation", []signal{conflict, explicitConfirmation, branchClue, missing}, unassigned},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check := func(in []signal) {
				t.Helper()
				got, err := json.Marshal(reduce(in))
				if err != nil || string(got) != tc.want {
					t.Fatalf("signals %v: got %s (error %v), want %s", in, got, err, tc.want)
				}
			}
			// Exercise every order, including redelivery of each individual signal.
			permutations(tc.signals, check)
			for _, s := range tc.signals {
				permutations(append(tc.signals, s), check)
			}
		})
	}
}

func permutations(in []signal, check func([]signal)) {
	var visit func(int)
	visit = func(i int) {
		if i == len(in) {
			check(in)
			return
		}
		for j := i; j < len(in); j++ {
			in[i], in[j] = in[j], in[i]
			visit(i + 1)
			in[i], in[j] = in[j], in[i]
		}
	}
	visit(0)
}
