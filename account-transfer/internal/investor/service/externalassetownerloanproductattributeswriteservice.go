package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/data"
)

// ExternalAssetOwnerLoanProductAttributesWriteService writes external asset owner
// loan product attributes.
type ExternalAssetOwnerLoanProductAttributesWriteService interface {
	CreateExternalAssetOwnerLoanProductAttribute(command *api.JsonCommand) (*data.CommandProcessingResult, error)
	UpdateExternalAssetOwnerLoanProductAttribute(command *api.JsonCommand, attributeKey, attributeValue string) (*data.CommandProcessingResult, error)
	DeleteExternalAssetOwnerLoanProductAttribute(command *api.JsonCommand) (*data.CommandProcessingResult, error)
}
