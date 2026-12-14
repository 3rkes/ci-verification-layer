// Package usagevaluefixture reconciles caller-supplied synthetic job records.
package usagevaluefixture

import (
	"fmt"
	"math/big"
	"strings"
)

// Attempt identifies a single execution within the fixture.
type Attempt struct {
	Run, Job string
	Number   int
}

type Usage struct {
	Attempt
	BilledQuantity, RateRevision string
}

// Amount contains a currency label and an exact numeric string.
// A rate uses Value as currency units per synthetic billed unit.
type Amount struct {
	Currency, Value string
}

type Contribution struct {
	Usage
	UnitRate Amount
	Value    string
}

type Result struct {
	Currency, Total, Delta string
	Contributions          []Contribution
}

func quantity(input string) (*big.Rat, bool) {
	r, ok := new(big.Rat).SetString(input)
	return r, ok && r.Sign() >= 0
}

// Reconcile subtracts the summed job values from the supplied comparison.
// Exact redeliveries are ignored. Any error leaves the whole result unverified
// (empty amounts and no contributions). Successful amounts use RatString.
func Reconcile(rows []Usage, rates map[string]Amount, comparison Amount) (Result, error) {
	target, ok := quantity(comparison.Value)
	if !ok || strings.TrimSpace(comparison.Currency) == "" || len(rows) == 0 {
		return Result{}, fmt.Errorf("missing jobs or invalid comparison")
	}
	total := new(big.Rat)
	result := Result{Currency: comparison.Currency}
	seen := make(map[Attempt]Usage)
	for _, row := range rows {
		if strings.TrimSpace(row.Run) == "" || strings.TrimSpace(row.Job) == "" || row.Number < 1 || strings.TrimSpace(row.RateRevision) == "" {
			return Result{}, fmt.Errorf("incomplete job identity or rate revision: %+v", row)
		}
		if first, found := seen[row.Attempt]; found {
			if first != row {
				return Result{}, fmt.Errorf("conflicting usage for %+v", row.Attempt)
			}
			continue
		}
		rate, found := rates[row.RateRevision]
		if !found || rate.Currency != comparison.Currency {
			return Result{}, fmt.Errorf("missing or incompatible rate %q for %+v", row.RateRevision, row.Attempt)
		}
		units, validUnits := quantity(row.BilledQuantity)
		unitRate, validRate := quantity(rate.Value)
		if !validUnits || !validRate {
			return Result{}, fmt.Errorf("invalid quantity or rate for %+v", row.Attempt)
		}
		value := new(big.Rat).Mul(units, unitRate)
		result.Contributions = append(result.Contributions, Contribution{row, rate, value.RatString()})
		total.Add(total, value)
		seen[row.Attempt] = row
	}
	result.Total = total.RatString()
	result.Delta = target.Sub(target, total).RatString()
	return result, nil
}
