// Package durationexact supplies local arithmetic for P1 waste report evidence.
// A future caller can pass validated wall-clock endpoints to Between, then
// aggregate canonical nanosecond counts with Add using its own inclusive limit.
// Callers must propagate errors before rendering or incorporating a count.
package durationexact

import (
	"errors"
	"math/big"
)

const nanosPerSecond = 1_000_000_000

// Endpoint represents a Unix second and a nanosecond offset in [0, 1e9).
// Before the epoch, Seconds is the floor (e.g. -1 ns is {-1, 999999999}).
type Endpoint struct {
	Seconds     int64
	Nanoseconds int64
}

// Between returns end minus start in canonical decimal nanoseconds.
func Between(start, end Endpoint, maximum string) (string, error) {
	for _, p := range []Endpoint{start, end} {
		if p.Nanoseconds < 0 || p.Nanoseconds >= nanosPerSecond {
			return "", errors.New("nanosecond offset outside second")
		}
	}
	delta := new(big.Int).Sub(big.NewInt(end.Seconds), big.NewInt(start.Seconds))
	delta.Mul(delta, big.NewInt(nanosPerSecond))
	delta.Add(delta, big.NewInt(end.Nanoseconds-start.Nanoseconds))
	if delta.Sign() < 0 {
		return "", errors.New("end precedes start")
	}
	return bounded(delta, maximum)
}

// Add returns the exact sum of two canonical nonnegative decimal counts.
func Add(a, b, maximum string) (string, error) {
	x, err := decimal(a)
	if err != nil {
		return "", err
	}
	y, err := decimal(b)
	if err != nil {
		return "", err
	}
	return bounded(x.Add(x, y), maximum)
}

func decimal(s string) (*big.Int, error) {
	if len(s) == 0 || (len(s) > 1 && s[0] == '0') {
		return nil, errors.New("expected canonical unsigned decimal")
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return nil, errors.New("expected ASCII decimal digit")
		}
	}
	n, _ := new(big.Int).SetString(s, 10)
	return n, nil
}

func bounded(n *big.Int, maximum string) (string, error) {
	limit, err := decimal(maximum)
	if err != nil {
		return "", err
	}
	if n.Cmp(limit) > 0 {
		return "", errors.New("nanosecond count exceeds maximum")
	}
	return n.String(), nil
}
