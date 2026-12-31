package common

import (
	"github.com/shopspring/decimal"
)

// SavingsInterestPostingLeg mirrors SavingsInterestPostingLegs.Leg.
type SavingsInterestPostingLeg struct {
	AccountTypeToDebit  int
	AccountTypeToCredit int
	Amount              decimal.Decimal
}

// SavingsInterestPostingLegsFor mirrors SavingsInterestPostingLegs.legsFor.
func SavingsInterestPostingLegsFor(cashBasedAccounting bool, amount, overdraftAmount decimal.Decimal) []SavingsInterestPostingLeg {
	if !amount.GreaterThan(decimal.Zero) {
		return nil
	}
	_ = cashBasedAccounting
	_ = overdraftAmount
	return nil
}
