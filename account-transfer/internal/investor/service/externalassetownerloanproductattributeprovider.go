package service

import (
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data/attribute"
)

// ExternalAssetOwnerLoanProductAttributeProvider discovers every
// ExternalAssetOwnerLoanProductAttribute implementation and exposes them as
// ready-to-use instances. Enum implementations contribute one instance per
// constant, non-enum implementations are instantiated through their no-arg
// constructor. Interfaces and abstract classes are skipped.
//
// In Java this uses the Reflections library to scan the classpath. Go has no
// classpath scanning at runtime, so this version returns a static list of the
// known attribute instances. If you need a registry-based approach, populate
// the slice via explicit registration from each attribute type's init or a
// central registration function.
type ExternalAssetOwnerLoanProductAttributeProvider struct {
	attributes []attribute.ExternalAssetOwnerLoanProductAttribute
}

func NewExternalAssetOwnerLoanProductAttributeProvider() *ExternalAssetOwnerLoanProductAttributeProvider {
	return &ExternalAssetOwnerLoanProductAttributeProvider{
		attributes: []attribute.ExternalAssetOwnerLoanProductAttribute{
			attribute.BuyDownFeeAmortizationStrategyDeferred,
			attribute.BuyDownFeeAmortizationStrategyImmediate,
			attribute.CapitalizedIncomeAmortizationStrategyDeferred,
			attribute.CapitalizedIncomeAmortizationStrategyImmediate,
			attribute.SettlementModelDefaultSettlement,
			attribute.SettlementModelDelayedSettlement,
			&attribute.ExcludedTransactionTypesExternalAssetOwnerLoanProductAttribute{},
		},
	}
}

// RetrieveAll returns every discovered attribute instance; enum implementations
// are expanded to their constants.
func (p *ExternalAssetOwnerLoanProductAttributeProvider) RetrieveAll() []attribute.ExternalAssetOwnerLoanProductAttribute {
	return p.attributes
}
