package accountnumberformat

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// AccountNumberFormatsApiResourceSwagger holds the request/response schema
// definitions used for OpenAPI documentation.
type AccountNumberFormatsApiResourceSwagger struct{}

// GetAccountNumberFormatsResponse is the response for listing account number formats.
type GetAccountNumberFormatsResponse struct{}

// GetAccountNumberFormatsIDResponse is the response for a single account number format.
type GetAccountNumberFormatsIDResponse struct {
	ID          int64                `json:"id"`
	AccountType *data.EnumOptionData `json:"accountType"`
	PrefixType  *data.EnumOptionData `json:"prefixType"`
}

// GetAccountNumberFormatsResponseTemplate is the template response.
type GetAccountNumberFormatsResponseTemplate struct {
	AccountTypeOptions []*data.EnumOptionData            `json:"accountTypeOptions"`
	PrefixTypeOptions  map[string][]*data.EnumOptionData `json:"prefixTypeOptions"`
}

// PostAccountNumberFormatsRequest is the request for creating an account number format.
type PostAccountNumberFormatsRequest struct {
	AccountType int64 `json:"accountType"`
	PrefixType  int64 `json:"prefixType"`
}

// PostAccountNumberFormatsResponse is the response for creating an account number format.
type PostAccountNumberFormatsResponse struct {
	ResourceID int64 `json:"resourceId"`
}

// PutAccountNumberFormatsRequest is the request for updating an account number format.
type PutAccountNumberFormatsRequest struct {
	PrefixType int64 `json:"prefixType"`
}

// PutAccountNumberFormatsResponse is the response for updating an account number format.
type PutAccountNumberFormatsResponse struct {
	ResourceID int64                                  `json:"resourceId"`
	Changes    *PutAccountNumberFormatsChangesSwagger `json:"changes"`
}

// PutAccountNumberFormatsChangesSwagger holds the changes of an update.
type PutAccountNumberFormatsChangesSwagger struct {
	PrefixType int64 `json:"prefixType"`
}

// DeleteAccountNumberFormatsResponse is the response for deleting an account number format.
type DeleteAccountNumberFormatsResponse struct {
	ResourceID int64 `json:"resourceId"`
}
