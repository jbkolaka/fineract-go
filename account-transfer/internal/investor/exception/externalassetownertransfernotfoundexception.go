package exception

import (
	"fmt"

	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	domain "github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/domain"
	exception "github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/exception"
)

// ExternalAssetOwnerTransferNotFoundException is thrown when an external asset
// owner transfer is not found.
type ExternalAssetOwnerTransferNotFoundException struct {
	*exception.AbstractPlatformResourceNotFoundException
}

func NewExternalAssetOwnerTransferNotFoundExceptionByExternalIDAndStatus(externalID *domain.ExternalID, externalTransferStatus investordata.ExternalTransferStatus) *ExternalAssetOwnerTransferNotFoundException {
	return &ExternalAssetOwnerTransferNotFoundException{
		AbstractPlatformResourceNotFoundException: exception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.external.asset.owner.transfer.external.id.and.status",
			fmt.Sprintf("External asset owner transfer with external id: %s and status: %s does not found", externalID.Value(), externalTransferStatus),
			externalID.Value(), externalTransferStatus,
		),
	}
}

func NewExternalAssetOwnerTransferNotFoundExceptionByExternalID(externalID *domain.ExternalID) *ExternalAssetOwnerTransferNotFoundException {
	return &ExternalAssetOwnerTransferNotFoundException{
		AbstractPlatformResourceNotFoundException: exception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.external.asset.owner.transfer.external.id",
			fmt.Sprintf("External asset owner transfer with external id: %s does not found", externalID.Value()),
			externalID.Value(),
		),
	}
}

func NewExternalAssetOwnerTransferNotFoundExceptionByID(id int64) *ExternalAssetOwnerTransferNotFoundException {
	return &ExternalAssetOwnerTransferNotFoundException{
		AbstractPlatformResourceNotFoundException: exception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.external.asset.owner.transfer.id",
			fmt.Sprintf("External asset owner transfer with id: %s does not found", id),
			id,
		),
	}
}
