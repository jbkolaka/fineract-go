// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/validation/StandingInstructionUpdateValidator.java
package validation

import (
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data/request"
)

// StandingInstructionUpdateValidator mirrors
// org.apache.fineract.portfolio.account.validation.StandingInstructionUpdateValidator.
type StandingInstructionUpdateValidator struct{}

// NewStandingInstructionUpdateValidator returns a new StandingInstructionUpdateValidator.
func NewStandingInstructionUpdateValidator() *StandingInstructionUpdateValidator {
	return &StandingInstructionUpdateValidator{}
}

// Validate rejects validFrom, validTill, or recurrenceOnMonthDay values that are
// non-empty but fail to parse with the request's format.
func (v *StandingInstructionUpdateValidator) Validate(req *request.StandingInstructionUpdateRequest) []Violation {
	if req == nil {
		return nil
	}
	var violations []Violation
	if req.ValidFrom != "" {
		if _, ok := parseDateString(req.ValidFrom, req.DateFormat); !ok {
			violations = append(violations, Violation{Property: propValidFrom, Template: standingInstructionMsgPrefix + "valid-from.invalid}"})
		}
	}
	if req.ValidTill != "" {
		if _, ok := parseDateString(req.ValidTill, req.DateFormat); !ok {
			violations = append(violations, Violation{Property: propValidTill, Template: standingInstructionMsgPrefix + "valid-till.invalid}"})
		}
	}
	if req.RecurrenceOnMonthDay != "" {
		if _, ok := parseMonthDayString(req.RecurrenceOnMonthDay, req.MonthDayFormat); !ok {
			violations = append(violations, Violation{Property: propRecurrenceOnMonthDay, Template: standingInstructionMsgPrefix + "recurrence-on-month-day.invalid}"})
		}
	}
	return violations
}

// IsValid reports whether req passes all update validation rules.
func (v *StandingInstructionUpdateValidator) IsValid(req *request.StandingInstructionUpdateRequest) bool {
	return len(v.Validate(req)) == 0
}
