package api

import "time"

// ExternalAssetOwnersApiResourceSwagger holds the request/response schema
// definitions used for OpenAPI documentation.
//
// In Java this is a container class holding nested @Schema-annotated DTOs.
// In Go these are plain structs; the OpenAPI metadata (examples, descriptions)
// is carried in doc comments for a swaggo/swag-style generator or a
// hand-maintained spec.
type ExternalAssetOwnersApiResourceSwagger struct{}

// PostInitiateTransferResponse is the response for initiating a transfer.
type PostInitiateTransferResponse struct {
	// ResourceID is the transfer ID.
	//
	// Example: 1
	ResourceID int64 `json:"resourceId"`

	// ResourceExternalID is the transfer external ID.
	//
	// Example: 36efeb06-d835-48a1-99eb-09bd1d348c1e
	ResourceExternalID string `json:"resourceExternalId"`

	// SubResourceID is the loan ID.
	//
	// Example: 2
	SubResourceID int64 `json:"subResourceId"`

	// SubResourceExternalID is the loan external ID.
	//
	// Example: 36efeb06-d835-48a1-99eb-09bd1d348c2e
	SubResourceExternalID string `json:"subResourceExternalId"`

	Changes *ExternalAssetOwnerTransferChangesData `json:"changes"`

	// DateFormat is the date format.
	//
	// Example: yyyy-MM-dd
	DateFormat string `json:"dateFormat"`

	// Locale is the locale.
	//
	// Example: en
	Locale string `json:"locale"`
}

// ExternalAssetOwnerTransferChangesData holds the changes made by a transfer.
type ExternalAssetOwnerTransferChangesData struct {
	// SettlementDate is the settlement date.
	//
	// Example: [2023, 5, 23]
	SettlementDate *time.Time `json:"settlementDate"`

	// OwnerExternalID is the external asset owner's external ID.
	//
	// Example: 1234567890987654321abc
	OwnerExternalID string `json:"ownerExternalId"`

	// TransferExternalID is the transfer's external ID.
	//
	// Example: 36efeb06-d835-48a1-99eb-09bd1d348c1e
	TransferExternalID string `json:"transferExternalId"`

	// PurchasePriceRatio is the purchase price ratio.
	//
	// Example: 1.23456789
	PurchasePriceRatio string `json:"purchasePriceRatio"`
}

// PostExternalAssetOwnerRequest is the request for creating an external asset owner.
type PostExternalAssetOwnerRequest struct {
	// OwnerExternalID is the external asset owner external ID.
	//
	// Example: 36efeb06-d835-48a1-99eb-09bd1d348c1e
	OwnerExternalID string `json:"ownerExternalId"`
}

// PostExternalAssetOwnerResponse is the response for creating an external asset owner.
type PostExternalAssetOwnerResponse struct {
	// ResourceID is the external asset owner ID.
	//
	// Example: 1
	ResourceID int64 `json:"resourceId"`
}

// PutExternalAssetOwnerLoanAttributeRequest is the request for updating a
// loan-level external asset owner attribute.
type PutExternalAssetOwnerLoanAttributeRequest struct {
	// AttributeKey is the attribute key.
	//
	// Example: EXCLUDED_TRANSACTION_TYPES
	AttributeKey string `json:"attributeKey"`

	// AttributeValue is the attribute value.
	//
	// Example: BUY_DOWN_FEE,BUY_DOWN_FEE_ADJUSTMENT
	AttributeValue string `json:"attributeValue"`
}
