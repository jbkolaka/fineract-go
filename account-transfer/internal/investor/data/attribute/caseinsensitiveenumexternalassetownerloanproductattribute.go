package attribute

import (
	"strings"
)

// ExternalAssetOwnerLoanProductAttribute is the base contract for external asset
// owner loan product attributes.
type ExternalAssetOwnerLoanProductAttribute interface {
	AttributeKey() string
	AttributeValue() string
	AttributeValues() []string
	Validate(attributeValue string) bool
	IsMultiValue() bool
	Normalize(attributeValue string) string
}

// CaseInsensitiveEnumExternalAssetOwnerLoanProductAttribute is implemented by
// enum-like attribute values that are matched case-insensitively against their
// constant name (e.g. DEFERRED, IMMEDIATE).
//
// In Java this is a self-bounded generic interface (E extends Enum<E> & ...).
// Go has no enums, so the enum constant name is exposed via Name() and the
// value list via the implementation's own Values() method; the default methods
// below are provided as package-level helpers so each enum implementation can
// delegate to them.
type CaseInsensitiveEnumExternalAssetOwnerLoanProductAttribute interface {
	ExternalAssetOwnerLoanProductAttribute
	Name() string
}

// attributeValueFor returns the attribute value for a case-insensitive enum
// attribute, which is its constant name. Matches the Java default
// getAttributeValue() { return name(); }.
func attributeValueFor(e CaseInsensitiveEnumExternalAssetOwnerLoanProductAttribute) string {
	return e.Name()
}

// attributeValuesFor returns all constant names for the enum attribute's
// declaring type, matching getAttributeValues(). Since Go has no reflection
// over enum constants, implementations pass their full list of values; this
// helper extracts the names.
func attributeValuesFor[T CaseInsensitiveEnumExternalAssetOwnerLoanProductAttribute](values []T) []string {
	names := make([]string, 0, len(values))
	for _, v := range values {
		names = append(names, v.Name())
	}
	return names
}

// validateCaseInsensitive validates an attribute value against the enum
// attribute's own value using the default normalize. Matches the Java default
// validate(String attributeValue).
func validateCaseInsensitive(e CaseInsensitiveEnumExternalAssetOwnerLoanProductAttribute, attributeValue string) bool {
	return attributeValueFor(e) == normalizeCaseInsensitive(attributeValue)
}

// isMultiValueCaseInsensitive always returns false for case-insensitive enum
// attributes, matching the Java default isMultiValue().
func isMultiValueCaseInsensitive() bool {
	return false
}

// normalizeCaseInsensitive trims and upper-cases the value using the root
// locale, matching the Java default normalize(String attributeValue).
func normalizeCaseInsensitive(attributeValue string) string {
	return strings.ToUpper(strings.TrimSpace(attributeValue))
}
