package common

// IsCashBasedAccounting mirrors AccountingValidations.isCashBasedAccounting.
func IsCashBasedAccounting(accountingRuleType int) bool {
	return AccountingRuleTypeCashBased.Value() == accountingRuleType
}

// IsAccrualPeriodicBasedAccounting mirrors AccountingValidations.isAccrualPeriodicBasedAccounting.
func IsAccrualPeriodicBasedAccounting(accountingRuleType int) bool {
	return AccountingRuleTypeAccrualPeriodic.Value() == accountingRuleType
}

// IsUpfrontAccrualAccounting mirrors AccountingValidations.isUpfrontAccrualAccounting.
func IsUpfrontAccrualAccounting(accountingRuleType int) bool {
	return AccountingRuleTypeAccrualUpfront.Value() == accountingRuleType
}

// IsAccrualBasedAccounting mirrors AccountingValidations.isAccrualBasedAccounting.
func IsAccrualBasedAccounting(accountingRuleType int) bool {
	return IsAccrualPeriodicBasedAccounting(accountingRuleType) || IsUpfrontAccrualAccounting(accountingRuleType)
}
