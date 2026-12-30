package api

// ExternalAssetOwnerLoanProductAttributesApiResourceSwagger holds the
// request/response schema definitions used for OpenAPI documentation.
//
// In Java this is a container class holding nested @Schema-annotated DTOs.
// In Go these are plain structs; the OpenAPI metadata (examples, descriptions)
// is carried in doc comments for use with a swaggo/swag-style generator or a
// hand-maintained spec.
type ExternalAssetOwnerLoanProductAttributesApiResourceSwagger struct{}

// PostExternalAssetOwnerLoanProductAttributeRequest is the request body for
// creating an external asset owner loan product attribute.
type PostExternalAssetOwnerLoanProductAttributeRequest struct {
	// AttributeKey is the attribute key, one of the keys returned by the loan
	// product attributes template endpoint, e.g. SETTLEMENT_MODEL or
	// EXCLUDED_TRANSACTION_TYPES.
	//
	// Example: SETTLEMENT_MODEL
	AttributeKey string `json:"attributeKey"`

	// AttributeValue is the attribute value. For multi-value attributes such as
	// EXCLUDED_TRANSACTION_TYPES this is a comma-separated list, e.g.
	// BUY_DOWN_FEE,BUY_DOWN_FEE_ADJUSTMENT.
	//
	// Example: DELAYED_SETTLEMENT
	AttributeValue string `json:"attributeValue"`
}

// PutExternalAssetOwnerLoanProductAttributeRequest is the request body for
// updating an external asset owner loan product attribute.
type PutExternalAssetOwnerLoanProductAttributeRequest struct {
	// AttributeKey is the attribute key, one of the keys returned by the loan
	// product attributes template endpoint, e.g. SETTLEMENT_MODEL or
	// EXCLUDED_TRANSACTION_TYPES.
	//
	// Example: SETTLEMENT_MODEL
	AttributeKey string `json:"attributeKey"`

	// AttributeValue is the attribute value. For multi-value attributes such as
	// EXCLUDED_TRANSACTION_TYPES this is a comma-separated list, e.g.
	// BUY_DOWN_FEE,BUY_DOWN_FEE_ADJUSTMENT.
	//
	// Example: DELAYED_SETTLEMENT_DISABLED
	AttributeValue string `json:"attributeValue"`
}
