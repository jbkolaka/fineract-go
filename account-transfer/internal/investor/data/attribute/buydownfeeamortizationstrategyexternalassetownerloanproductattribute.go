package attribute

import "strings"

// BuyDownFeeAmortizationStrategyExternalAssetOwnerLoanProductAttribute represents
// the amortization strategy for a buy-down fee, as an external asset owner loan
// product attribute.
type BuyDownFeeAmortizationStrategyExternalAssetOwnerLoanProductAttribute struct {
	name string
}

const BuyDownFeeAmortizationStrategyAttributeKey = "BUY_DOWN_FEE_AMORTIZATION_STRATEGY"

var (
	BuyDownFeeAmortizationStrategyDeferred  = BuyDownFeeAmortizationStrategyExternalAssetOwnerLoanProductAttribute{name: "DEFERRED"}
	BuyDownFeeAmortizationStrategyImmediate = BuyDownFeeAmortizationStrategyExternalAssetOwnerLoanProductAttribute{name: "IMMEDIATE"}
)

var allBuyDownFeeAmortizationStrategies = []BuyDownFeeAmortizationStrategyExternalAssetOwnerLoanProductAttribute{
	BuyDownFeeAmortizationStrategyDeferred,
	BuyDownFeeAmortizationStrategyImmediate,
}

func (b BuyDownFeeAmortizationStrategyExternalAssetOwnerLoanProductAttribute) Name() string {
	return b.name
}

func (b BuyDownFeeAmortizationStrategyExternalAssetOwnerLoanProductAttribute) String() string {
	return b.name
}

// AttributeKey returns the attribute key for this attribute, matching the Java
// getAttributeKey() method.
func (b BuyDownFeeAmortizationStrategyExternalAssetOwnerLoanProductAttribute) AttributeKey() string {
	return BuyDownFeeAmortizationStrategyAttributeKey
}

// ValueOfBuyDownFeeAmortizationStrategy returns the strategy matching the given
// name (case-insensitive), matching the CaseInsensitiveEnum interface contract.
func ValueOfBuyDownFeeAmortizationStrategy(name string) (BuyDownFeeAmortizationStrategyExternalAssetOwnerLoanProductAttribute, bool) {
	for _, s := range allBuyDownFeeAmortizationStrategies {
		if strings.EqualFold(s.name, name) {
			return s, true
		}
	}
	return BuyDownFeeAmortizationStrategyExternalAssetOwnerLoanProductAttribute{}, false
}
