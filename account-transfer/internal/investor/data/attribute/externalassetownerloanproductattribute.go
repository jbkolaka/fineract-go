package attribute

// ExternalAssetOwnerLoanProductAttribute is the base contract for external asset
// owner loan product attributes.
type ExternalAssetOwnerLoanProductAttribute interface {
	AttributeKey() string
	AttributeValue() string
	AttributeValues() []string
	Validate(attributeValue string) bool
	IsMultiValue() bool

	// Normalize converts an already validated attribute value into its canonical,
	// storable form. Implementations that accept loosely formatted input (padding
	// around separators) return the normalised value here, so that the persisted
	// value is always canonical.
	Normalize(attributeValue string) string
}

// NormalizeAttributeValue provides the default normalization behavior (identity)
// for implementations that do not override it. Go interfaces cannot declare
// default method implementations, so implementations that want the Java default
// should delegate to this helper.
func NormalizeAttributeValue(attributeValue string) string {
	return attributeValue
}
