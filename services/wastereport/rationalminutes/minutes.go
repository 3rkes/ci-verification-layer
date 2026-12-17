// Package rationalminutes converts measured accounting minutes to nanoseconds.
// The intended P1 caller consumes selfserveaccount's RatString subtotal before
// rendering or serialization. Wiring that caller awaits #655 sign-off.
package rationalminutes

import (
	"errors"
	"math/big"
	"regexp"
)

var minuteSyntax = regexp.MustCompile(`^(0|[1-9][0-9]*)(/[1-9][0-9]*)?$`)

// Nanoseconds converts a nonnegative, canonical big.Rat.RatString duration.
// It returns a newly allocated integer on success, or nil on invalid input
// or a duration that cannot be measured in whole microseconds.
func Nanoseconds(minutes string) (*big.Int, error) {
	if !minuteSyntax.MatchString(minutes) {
		return nil, errors.New("invalid accounting minute syntax")
	}
	duration, ok := new(big.Rat).SetString(minutes)
	if !ok || duration.RatString() != minutes {
		return nil, errors.New("expected canonical accounting minutes")
	}

	scaled := new(big.Int).Mul(duration.Num(), big.NewInt(60_000_000))
	var remainder big.Int
	micros, _ := new(big.Int).QuoRem(scaled, duration.Denom(), &remainder)
	if remainder.Sign() != 0 {
		return nil, errors.New("duration contains a fractional microsecond")
	}
	return micros.Mul(micros, big.NewInt(1_000)), nil
}
