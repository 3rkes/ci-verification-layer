package rationalminutes

import (
	"errors"
	"fmt"
	"math/big"
)

// verifiedObservedNanoseconds checks only the fixture's arithmetic.
// A match establishes neither full coverage nor billable time.
func verifiedObservedNanoseconds(assigned, fixed, unassigned, observed string) (*big.Int, error) {
	var sum big.Int
	for _, part := range []struct{ name, minutes string }{
		{"assigned", assigned},
		{"fixed", fixed},
		{"unassigned", unassigned},
	} {
		ns, err := Nanoseconds(part.minutes)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", part.name, err)
		}
		sum.Add(&sum, ns)
	}

	total, err := Nanoseconds(observed)
	if err != nil {
		return nil, fmt.Errorf("observed: %w", err)
	}
	if sum.Cmp(total) != 0 {
		return nil, errors.New("accounting buckets do not sum to observed time")
	}
	return total, nil
}
