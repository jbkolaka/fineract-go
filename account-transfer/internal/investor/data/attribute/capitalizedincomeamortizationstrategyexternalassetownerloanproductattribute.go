package attribute

import "strings"

// CapitalizedIncomeAmortizationStrategyExternalAssetOwnerLoanProductAttribute represents
// the amortization strategy for capitalized income, as an external asset owner loan
// product attribute.
type CapitalizedIncomeAmortizationStrategyExternalAssetOwnerLoanProductAttribute struct {
	name string
}

const CapitalizedIncomeAmortizationStrategyAttributeKey = "CAPITALIZED_INCOME_AMORTIZATION_STRATEGY"

var (
	CapitalizedIncomeAmortizationStrategyDeferred  = CapitalizedIncomeAmortizationStrategyExternalAssetOwnerLoanProductAttribute{name: "DEFERRED"}
	CapitalizedIncomeAmortizationStrategyImmediate = CapitalizedIncomeAmortizationStrategyExternalAssetOwnerLoanProductAttribute{name: "IMMEDIATE"}
)

var allCapitalizedIncomeAmortizationStrategies = []CapitalizedIncomeAmortizationStrategyExternalAssetOwnerLoanProductAttribute{
	CapitalizedIncomeAmortizationStrategyDeferred,
	CapitalizedIncomeAmortizationStrategyImmediate,
}

func (c CapitalizedIncomeAmortizationStrategyExternalAssetOwnerLoanProductAttribute) Name() string {
	return c.name
}

func (c CapitalizedIncomeAmortizationStrategyExternalAssetOwnerLoanProductAttribute) String() string {
	return c.name
}

// AttributeKey returns the attribute key for this attribute, matching the Java
// getAttributeKey() method.
func (c CapitalizedIncomeAmortizationStrategyExternalAssetOwnerLoanProductAttribute) AttributeKey() string {
	return CapitalizedIncomeAmortizationStrategyAttributeKey
}

// ValueOfCapitalizedIncomeAmortizationStrategy returns the strategy matching the
// given name (case-insensitive), matching the CaseInsensitiveEnum interface contract.
func ValueOfCapitalizedIncomeAmortizationStrategy(name string) (CapitalizedIncomeAmortizationStrategyExternalAssetOwnerLoanProductAttribute, bool) {
	for _, s := range allCapitalizedIncomeAmortizationStrategies {
		if strings.EqualFold(s.name, name) {
			return s, true
		}
	}
	return CapitalizedIncomeAmortizationStrategyExternalAssetOwnerLoanProductAttribute{}, false
}
