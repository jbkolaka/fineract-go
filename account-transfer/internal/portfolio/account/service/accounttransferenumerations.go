package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/core"

	account "github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/domain"
)

// AccountTransferEnumerations provides EnumOptionData helpers.
type AccountTransferEnumerations struct{}

func AccountType(t *int) *core.EnumOptionData {
	if t == nil {
		return nil
	}
	switch account.PortfolioAccountType(*t) {
	case account.PortfolioAccountTypeLoan:
		return &core.EnumOptionData{ID: 1, Code: "accountType.loan", Value: "Loan Account"}
	case account.PortfolioAccountTypeSavings:
		return &core.EnumOptionData{ID: 2, Code: "accountType.savings", Value: "Savings Account"}
	}
	return nil
}

func RecurrenceType(t *int) *core.EnumOptionData {
	if t == nil {
		return nil
	}
	switch domain.AccountTransferRecurrenceType(*t) {
	case domain.AccountTransferRecurrenceTypePeriodic:
		return &core.EnumOptionData{ID: 1, Code: "accountTransferRecurrenceType.periodic", Value: "Periodic Recurrence"}
	case domain.AccountTransferRecurrenceTypeAsPerDues:
		return &core.EnumOptionData{ID: 2, Code: "accountTransferRecurrenceType.as.per.dues", Value: "As Per Dues Recurrence"}
	}
	return nil
}

func TransferType(t *int) *core.EnumOptionData {
	if t == nil {
		return nil
	}
	switch domain.AccountTransferType(*t) {
	case domain.AccountTransferTypeAccountTransfer:
		return &core.EnumOptionData{ID: 1, Code: "accountTransferType.account.transfer", Value: "Account Transfer"}
	case domain.AccountTransferTypeLoanRepayment:
		return &core.EnumOptionData{ID: 2, Code: "accountTransferType.loan.repayment", Value: "Loan Repayment"}
	case domain.AccountTransferTypeChargePayment:
		return &core.EnumOptionData{ID: 3, Code: "accountTransferType.charge.payment", Value: "Charge Payment"}
	case domain.AccountTransferTypeInterestTransfer:
		return &core.EnumOptionData{ID: 4, Code: "accountTransferType.interest.transfer", Value: "Interest Transfer"}
	case domain.AccountTransferTypeLoanDownPayment:
		return &core.EnumOptionData{ID: 5, Code: "accountTransferType.loan.downpayment", Value: "Loan Down Payment"}
	}
	return nil
}

func StandingInstructionPriority(t *int) *core.EnumOptionData {
	if t == nil {
		return nil
	}
	switch domain.StandingInstructionPriority(*t) {
	case domain.StandingInstructionPriorityUrgent:
		return &core.EnumOptionData{ID: 1, Code: "standingInstructionPriority.urgent", Value: "Urgent Priority"}
	case domain.StandingInstructionPriorityHigh:
		return &core.EnumOptionData{ID: 2, Code: "standingInstructionPriority.high", Value: "High Priority"}
	case domain.StandingInstructionPriorityMedium:
		return &core.EnumOptionData{ID: 3, Code: "standingInstructionPriority.medium", Value: "Medium Priority"}
	case domain.StandingInstructionPriorityLow:
		return &core.EnumOptionData{ID: 4, Code: "standingInstructionPriority.low", Value: "Low Priority"}
	}
	return nil
}

func StandingInstructionStatus(t *int) *core.EnumOptionData {
	if t == nil {
		return nil
	}
	switch domain.StandingInstructionStatus(*t) {
	case domain.StandingInstructionStatusActive:
		return &core.EnumOptionData{ID: 1, Code: "standingInstructionStatus.active", Value: "Active"}
	case domain.StandingInstructionStatusDisabled:
		return &core.EnumOptionData{ID: 2, Code: "standingInstructionStatus.disabled", Value: "Disabled"}
	case domain.StandingInstructionStatusDeleted:
		return &core.EnumOptionData{ID: 3, Code: "standingInstructionStatus.deleted", Value: "Deleted"}
	}
	return nil
}

func StandingInstructionType(t *int) *core.EnumOptionData {
	if t == nil {
		return nil
	}
	switch domain.StandingInstructionType(*t) {
	case domain.StandingInstructionTypeFixed:
		return &core.EnumOptionData{ID: 1, Code: "standingInstructionType.fixed", Value: "Fixed"}
	case domain.StandingInstructionTypeDues:
		return &core.EnumOptionData{ID: 2, Code: "standingInstructionType.dues", Value: "Dues"}
	}
	return nil
}
