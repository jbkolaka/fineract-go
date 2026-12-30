package exception

import (
	"fmt"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// ExternalAssetOwnerNotFoundException is thrown when an external asset owner
// with the given external id is not found.
type ExternalAssetOwnerNotFoundException struct {
	*exception.AbstractPlatformResourceNotFoundException
}

func NewExternalAssetOwnerNotFoundException(externalID *domain.ExternalID) *ExternalAssetOwnerNotFoundException {
	return &ExternalAssetOwnerNotFoundException{
		AbstractPlatformResourceNotFoundException: exception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.external.asset.owner.external.id",
			fmt.Sprintf("External asset owner with external id: %s does not found", externalID.Value()),
			externalID.Value(),
		),
	}
}
