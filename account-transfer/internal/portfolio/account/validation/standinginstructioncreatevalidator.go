// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/validation/StandingInstructionCreateValidator.java
package validation

import (
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data/request"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/domain"
)

const (
	standingInstructionMsgPrefix = "{org.apache.fineract.portfolio.account.standinginstruction."

	propValidFrom            = "validFrom"
	propValidTill            = "validTill"
	propAmount               = "amount"
	propTransferType         = "transferType"
	propInstructionType      = "instructionType"
	propRecurrenceType       = "recurrenceType"
	propRecurrenceFrequency  = "recurrenceFrequency"
	propRecurrenceInterval   = "recurrenceInterval"
	propRecurrenceOnMonthDay = "recurrenceOnMonthDay"

	periodFrequencyMonthly = 2
	periodFrequencyYearly  = 3
)

// StandingInstructionCreateValidator mirrors
// org.apache.fineract.portfolio.account.validation.StandingInstructionCreateValidator.
type StandingInstructionCreateValidator struct{}

// NewStandingInstructionCreateValidator returns a new StandingInstructionCreateValidator.
func NewStandingInstructionCreateValidator() *StandingInstructionCreateValidator {
	return &StandingInstructionCreateValidator{}
}

// Validate runs cross-field rules on a StandingInstructionCreationRequest.
// Returns nil/empty when valid.
func (v *StandingInstructionCreateValidator) Validate(req *request.StandingInstructionCreationRequest) []Violation {
	if req == nil {
		return nil
	}
	var violations []Violation
	violations = append(violations, checkCreateDates(req)...)
	violations = append(violations, checkCreateRecurrence(req)...)
	violations = append(violations, checkInstructionTypeAgainstAmount(req)...)
	violations = append(violations, checkSavingsTargetRestrictions(req)...)
	violations = append(violations, checkTransferTypeAgainstAccountTypes(req)...)
	return violations
}

// IsValid reports whether req passes all cross-field create validation rules.
func (v *StandingInstructionCreateValidator) IsValid(req *request.StandingInstructionCreationRequest) bool {
	return len(v.Validate(req)) == 0
}

func checkCreateDates(req *request.StandingInstructionCreationRequest) []Violation {
	validFrom, ok := parseDateString(req.ValidFrom, req.DateFormat)
	if !ok {
		return []Violation{{Property: propValidFrom, Template: standingInstructionMsgPrefix + "valid-from.not-null}"}}
	}
	if strings.TrimSpace(req.ValidTill) == "" {
		return nil
	}
	validTill, ok := parseDateString(req.ValidTill, req.DateFormat)
	if !ok {
		return []Violation{{Property: propValidTill, Template: standingInstructionMsgPrefix + "valid-till.invalid}"}}
	}
	if validTill.Before(validFrom) {
		return []Violation{{Property: propValidTill, Template: standingInstructionMsgPrefix + "valid-till.before-valid-from}"}}
	}
	return nil
}

func checkCreateRecurrence(req *request.StandingInstructionCreationRequest) []Violation {
	var violations []Violation
	if req.RecurrenceType != nil && domain.AccountTransferRecurrenceTypeFromInt(*req.RecurrenceType).IsPeriodicRecurrence() {
		if req.RecurrenceInterval == nil {
			violations = append(violations, Violation{Property: propRecurrenceInterval, Template: standingInstructionMsgPrefix + "recurrence-interval.not-null}"})
		}
		if req.RecurrenceFrequency == nil {
			violations = append(violations, Violation{Property: propRecurrenceFrequency, Template: standingInstructionMsgPrefix + "recurrence-frequency.not-null}"})
		}
	}

	_, validMonthDay := parseMonthDayString(req.RecurrenceOnMonthDay, req.MonthDayFormat)
	if strings.TrimSpace(req.RecurrenceOnMonthDay) != "" && !validMonthDay {
		violations = append(violations, Violation{Property: propRecurrenceOnMonthDay, Template: standingInstructionMsgPrefix + "recurrence-on-month-day.invalid}"})
	} else if req.RecurrenceFrequency != nil {
		freq := *req.RecurrenceFrequency
		if (freq == periodFrequencyMonthly || freq == periodFrequencyYearly) && !validMonthDay {
			violations = append(violations, Violation{Property: propRecurrenceOnMonthDay, Template: standingInstructionMsgPrefix + "recurrence-on-month-day.not-null}"})
		}
	}
	return violations
}

func checkInstructionTypeAgainstAmount(req *request.StandingInstructionCreationRequest) []Violation {
	if req.InstructionType == nil {
		return nil
	}
	if domain.StandingInstructionTypeFromInt(*req.InstructionType).IsFixedAmoutTransfer() && req.Amount == nil {
		return []Violation{{Property: propAmount, Template: standingInstructionMsgPrefix + "amount.not-null}"}}
	}
	return nil
}

func checkSavingsTargetRestrictions(req *request.StandingInstructionCreationRequest) []Violation {
	if req.ToAccountType == nil || account.PortfolioAccountTypeFromInt(*req.ToAccountType) != account.PortfolioAccountTypeSavings {
		return nil
	}
	var violations []Violation
	if req.InstructionType == nil || *req.InstructionType != 1 {
		violations = append(violations, Violation{Property: propInstructionType, Template: standingInstructionMsgPrefix + "instruction-type.invalid-for-savings-target}"})
	}
	if req.RecurrenceType == nil || *req.RecurrenceType != 1 {
		violations = append(violations, Violation{Property: propRecurrenceType, Template: standingInstructionMsgPrefix + "recurrence-type.invalid-for-savings-target}"})
	}
	return violations
}

func checkTransferTypeAgainstAccountTypes(req *request.StandingInstructionCreationRequest) []Violation {
	if req.TransferType == nil || req.FromAccountType == nil || req.ToAccountType == nil {
		return nil
	}
	transferType := domain.AccountTransferTypeFromInt(*req.TransferType)
	from := account.PortfolioAccountTypeFromInt(*req.FromAccountType)
	to := account.PortfolioAccountTypeFromInt(*req.ToAccountType)
	if transferType.IsAccountTransfer() && (from == account.PortfolioAccountTypeLoan || to == account.PortfolioAccountTypeLoan) {
		return []Violation{{Property: propTransferType, Template: standingInstructionMsgPrefix + "transfer-type.not-account-transfer}"}}
	}
	if transferType.IsLoanRepayment() && (from == account.PortfolioAccountTypeLoan || to == account.PortfolioAccountTypeSavings) {
		return []Violation{{Property: propTransferType, Template: standingInstructionMsgPrefix + "transfer-type.not-loan-repayment}"}}
	}
	return nil
}

func parseDateString(value, format string) (time.Time, bool) {
	v := strings.TrimSpace(value)
	if v == "" {
		return time.Time{}, false
	}
	layout := javaDateFormatToGoLayout(format)
	t, err := time.Parse(layout, v)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func parseMonthDayString(value, format string) (time.Time, bool) {
	v := strings.TrimSpace(value)
	if v == "" {
		return time.Time{}, false
	}
	layout := javaMonthDayFormatToGoLayout(format)
	t, err := time.Parse(layout, v)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func javaDateFormatToGoLayout(format string) string {
	switch strings.TrimSpace(format) {
	case "", "yyyy-MM-dd":
		return "2006-01-02"
	case "dd MMMM yyyy":
		return "02 January 2006"
	case "dd MMM yyyy":
		return "02 Jan 2006"
	case "dd/MM/yyyy":
		return "02/01/2006"
	case "MM/dd/yyyy":
		return "01/02/2006"
	default:
		r := strings.NewReplacer("yyyy", "2006", "MMMM", "January", "MMM", "Jan", "MM", "01", "dd", "02")
		return r.Replace(format)
	}
}

func javaMonthDayFormatToGoLayout(format string) string {
	switch strings.TrimSpace(format) {
	case "", "dd MMMM":
		return "02 January"
	case "dd MMM":
		return "02 Jan"
	case "MM-dd":
		return "01-02"
	case "dd-MM":
		return "02-01"
	default:
		r := strings.NewReplacer("MMMM", "January", "MMM", "Jan", "MM", "01", "dd", "02")
		return r.Replace(format)
	}
}
