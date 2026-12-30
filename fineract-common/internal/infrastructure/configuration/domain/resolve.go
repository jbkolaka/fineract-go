package domain

import (
	loandomomain "github.com/jbkolaka/fineract-go/fineract-common/internal/portfolio/loanaccount/domain"
)

// resolveAllLoanStatuses maps the allowed loan status values to loan statuses.
func resolveAllLoanStatuses(allowedValues ...*AllowedValues) []loandomomain.LoanStatus {
	var result []loandomomain.LoanStatus
	seen := make(map[loandomomain.LoanStatus]struct{})
	for _, a := range allowedValues {
		for _, value := range a.Values() {
			for _, status := range loandomomain.AllLoanStatuses() {
				if status.Name() == value && status != loandomomain.LoanStatusInvalid {
					if _, ok := seen[status]; !ok {
						seen[status] = struct{}{}
						result = append(result, status)
					}
				}
			}
		}
	}
	return result
}

func defaultAllowedValue(a *AllowedValues) string {
	if a == nil {
		return ""
	}
	if a.HasDefault() {
		return a.DefaultValue()
	}
	if len(a.Values()) > 0 {
		return a.Values()[0]
	}
	return ""
}

func resolveChargeAccrualDate(a *AllowedValues) *ChargeAccrualDateConfig {
	if defaultAllowedValue(a) == "submitted-date" {
		return &ChargeAccrualDateConfigSubmittedDate
	}
	return &ChargeAccrualDateConfigDueDate
}

func resolveChargeAccrualTime(a *AllowedValues) *ChargeAccrualTimeConfig {
	if defaultAllowedValue(a) == "real-time" {
		return &ChargeAccrualTimeConfigRealTime
	}
	return &ChargeAccrualTimeConfigEOD
}

func resolveNextPaymentDueDate(a *AllowedValues) *NextPaymentDueDateConfig {
	if defaultAllowedValue(a) == "next-unpaid-due-date" {
		return &NextPaymentDueDateConfigNextUnpaidDueDate
	}
	return &NextPaymentDueDateConfigEarliestUnpaidDate
}

func resolveOutstandingInterestStrategy(a *AllowedValues) *OutstandingInterestStrategyConfig {
	if defaultAllowedValue(a) == OutstandingInterestStrategyConfigPayableOutstandingInterest.GetValue() {
		return &OutstandingInterestStrategyConfigPayableOutstandingInterest
	}
	return &OutstandingInterestStrategyConfigTotalOutstandingInterest
}
