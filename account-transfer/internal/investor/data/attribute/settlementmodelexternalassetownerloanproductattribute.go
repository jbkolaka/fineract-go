package attribute

// SettlementModelExternalAssetOwnerLoanProductAttribute represents the settlement
// model for an external asset owner loan product.
type SettlementModelExternalAssetOwnerLoanProductAttribute struct {
	name string
}

const SettlementModelAttributeKey = "SETTLEMENT_MODEL"

var (
	SettlementModelDefaultSettlement = SettlementModelExternalAssetOwnerLoanProductAttribute{name: "DEFAULT_SETTLEMENT"}
	SettlementModelDelayedSettlement = SettlementModelExternalAssetOwnerLoanProductAttribute{name: "DELAYED_SETTLEMENT"}
)

var allSettlementModels = []SettlementModelExternalAssetOwnerLoanProductAttribute{
	SettlementModelDefaultSettlement,
	SettlementModelDelayedSettlement,
}

func (s SettlementModelExternalAssetOwnerLoanProductAttribute) Name() string {
	return s.name
}

func (s SettlementModelExternalAssetOwnerLoanProductAttribute) String() string {
	return s.name
}

func (s SettlementModelExternalAssetOwnerLoanProductAttribute) AttributeKey() string {
	return SettlementModelAttributeKey
}

func (s SettlementModelExternalAssetOwnerLoanProductAttribute) AttributeValue() string {
	return s.name
}

func (s SettlementModelExternalAssetOwnerLoanProductAttribute) AttributeValues() []string {
	values := make([]string, 0, len(allSettlementModels))
	for _, m := range allSettlementModels {
		values = append(values, m.name)
	}
	return values
}

func (s SettlementModelExternalAssetOwnerLoanProductAttribute) Validate(attributeValue string) bool {
	return s.AttributeValue() == attributeValue
}

func (s SettlementModelExternalAssetOwnerLoanProductAttribute) IsMultiValue() bool {
	return false
}

// Normalize provides the identity normalization (this attribute does not accept
// loosely formatted input), matching the Java default from the parent interface.
func (s SettlementModelExternalAssetOwnerLoanProductAttribute) Normalize(attributeValue string) string {
	return NormalizeAttributeValue(attributeValue)
}

var _ ExternalAssetOwnerLoanProductAttribute = SettlementModelDefaultSettlement
