// Package wastehistorydiagnostic exercises offline presentation using synthetic inputs.
package wastehistorydiagnostic

import (
	"strconv"
	"strings"
	"testing"
)

type reason string

const (
	budget     reason = "budget-shortfall"
	incomplete reason = "incomplete-evidence"
	retention  reason = "unverified-retention"
	invalid    reason = "invalid-input"
)

// A cohort identifies the exact set of runs in this synthetic fixture.
type scope struct {
	start, end int
	cohort     string
}

type report struct {
	cause           reason
	requested       scope
	observedMinutes *int
}

// Supplied separately by the fixture's independent scope check for the optional-work reduction.
type verifiedReduction struct {
	original, reduced scope
}

func present(r report, check *verifiedReduction) string {
	var message string
	switch r.cause {
	case budget:
		message = "The plan exceeds its budget. A smaller plan for the same interval and cohort is unavailable."
		if check != nil && r.requested.start < r.requested.end && r.requested.cohort != "" &&
			check.original == r.requested && check.reduced == r.requested {
			message = "The plan exceeds its budget. Remove the verified optional planning work to keep the same interval and cohort."
		}
	case incomplete:
		message = "Evidence covers only part of the request. Use the observed figures only."
	case retention:
		message = "History retention is unverified. Leave coverage of the requested interval unknown."
	default:
		message = "The diagnostic input is invalid. Correct the input before interpreting the report."
	}
	subtotal := "unknown"
	if (r.cause == incomplete || r.cause == retention) && r.observedMinutes != nil && *r.observedMinutes >= 0 {
		subtotal = strconv.Itoa(*r.observedMinutes) + " minutes"
	}
	return message + "\nObserved subtotal: " + subtotal + "\nRequested interval total: unknown\nReport timing: unverified"
}

const private = "PRIVATE_SENTINEL"
const privateURL = "https://fixture.invalid/" + private
const privateEmail = "synthetic@example.invalid"

func assertPresentation(t *testing.T, got, message, subtotal string) {
	t.Helper()
	want := message + "\nObserved subtotal: " + subtotal + "\nRequested interval total: unknown\nReport timing: unverified"
	if got != want {
		t.Error("presentation differs from the fixed partial-result text")
	}
	for _, forbidden := range []string{private, privateEmail, "https://", "success", "within 15 minutes"} {
		if strings.Contains(got, forbidden) {
			t.Error("presentation contains private input or a misleading success claim")
		}
	}
}

func TestBudgetRequiresIndependentExactScope(t *testing.T) {
	request := scope{1, 31, privateURL}
	for _, tc := range []struct {
		name  string
		proof *verifiedReduction
	}{
		{"absent", nil},
		{"different original", &verifiedReduction{scope{1, 30, privateURL}, request}},
		{"later start", &verifiedReduction{request, scope{2, 31, privateURL}}},
		{"earlier end", &verifiedReduction{request, scope{1, 30, privateURL}}},
		{"different cohort", &verifiedReduction{request, scope{1, 31, privateEmail}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertPresentation(t, present(report{budget, request, nil}, tc.proof),
				"The plan exceeds its budget. A smaller plan for the same interval and cohort is unavailable.", "unknown")
		})
	}
}

func TestVerifiedOptionalWorkPreservesRequest(t *testing.T) {
	request := scope{1, 31, privateURL}
	assertPresentation(t, present(report{budget, request, nil}, &verifiedReduction{request, request}),
		"The plan exceeds its budget. Remove the verified optional planning work to keep the same interval and cohort.", "unknown")
}

func TestIncompleteEvidencePreservesMeasuredZero(t *testing.T) {
	zero := 0
	assertPresentation(t, present(report{cause: incomplete, observedMinutes: &zero}, nil),
		"Evidence covers only part of the request. Use the observed figures only.", "0 minutes")
}

func TestUnverifiedRetentionPreservesObservedSubtotal(t *testing.T) {
	minutes := 12
	assertPresentation(t, present(report{cause: retention, observedMinutes: &minutes}, nil),
		"History retention is unverified. Leave coverage of the requested interval unknown.", "12 minutes")
}

func TestInvalidOrUnknownInputSuppressesObservedSubtotal(t *testing.T) {
	minutes := 7
	for _, cause := range []reason{invalid, reason(privateURL + privateEmail + "\nsuccess")} {
		assertPresentation(t, present(report{cause: cause, observedMinutes: &minutes}, nil),
			"The diagnostic input is invalid. Correct the input before interpreting the report.", "unknown")
	}
}

func TestBudgetOnlyPlanningSuppressesObservedSubtotal(t *testing.T) {
	minutes := 7
	request := scope{1, 31, privateURL}
	r := report{budget, request, &minutes}
	assertPresentation(t, present(r, nil),
		"The plan exceeds its budget. A smaller plan for the same interval and cohort is unavailable.", "unknown")
	assertPresentation(t, present(r, &verifiedReduction{request, request}),
		"The plan exceeds its budget. Remove the verified optional planning work to keep the same interval and cohort.", "unknown")
}
