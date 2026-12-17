package durationexact

import "errors"

type retryClass uint8

const (
	classUnknown retryClass = iota
	classOriginal
	classRetry
)

type classifiedMeasurement struct {
	job   MeasuredJob
	class retryClass
}

// verifyMeasuredRetrySubset keeps a verified observed subtotal even when the
// supplied classifications or retry claim cannot establish a retry subtotal.
// Only a nil error certifies both counts.
func verifyMeasuredRetrySubset(rows []classifiedMeasurement, maximum, observedClaim, retryClaim string) (string, string, error) {
	jobs := make([]MeasuredJob, len(rows))
	for i, row := range rows {
		jobs[i] = row.job
	}
	observed, err := VerifySubtotal(jobs, maximum, observedClaim)
	if err != nil {
		return "", "", err
	}

	retry := "0"
	for _, row := range rows {
		switch row.class {
		case classOriginal:
			continue
		case classRetry:
			elapsed, err := Between(row.job.Start, row.job.End, maximum)
			if err != nil {
				return observed, "", err
			}
			retry, err = Add(retry, elapsed, maximum)
			if err != nil {
				return observed, "", err
			}
		default:
			return observed, "", errors.New("unknown retry classification")
		}
	}
	if retry != retryClaim {
		return observed, "", errors.New("retry subtotal does not match measured retries")
	}
	return observed, retry, nil
}
