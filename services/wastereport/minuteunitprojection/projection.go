// Package minuteunitprojection displays durations from local synthetic attempts.
package minuteunitprojection

import "math/big"

// Report records known time even when a missing measurement makes it partial.
type Report struct {
	KnownSeconds    *big.Int
	KnownMinutes    string
	UnknownAttempts int
	ModeledUnits    *big.Int // nil for a missing model or incomplete input
}

func (r Report) Complete() bool { return r.UnknownAttempts == 0 }

// Project accepts one whole-second measurement per attempt. A nil entry
// represents missing evidence. A supplied rule models each attempt independently.
func Project(attempts []*uint64, model func(seconds uint64) uint64) Report {
	report := Report{KnownSeconds: new(big.Int)}
	units := new(big.Int)
	var value big.Int
	for _, attempt := range attempts {
		if attempt == nil {
			report.UnknownAttempts++
			continue
		}
		seconds := *attempt
		report.KnownSeconds.Add(report.KnownSeconds, value.SetUint64(seconds))
		if model != nil {
			units.Add(units, value.SetUint64(model(seconds)))
		}
	}
	minutes := new(big.Rat).SetFrac(report.KnownSeconds, big.NewInt(60))
	if digits, exact := minutes.FloatPrec(); exact {
		report.KnownMinutes = minutes.FloatString(digits)
	} else {
		report.KnownMinutes = minutes.RatString()
	}
	if model != nil && report.Complete() {
		report.ModeledUnits = units
	}
	return report
}
