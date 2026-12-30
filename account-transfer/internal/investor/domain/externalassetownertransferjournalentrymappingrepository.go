package domain

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// ExternalAssetOwnerTransferJournalEntryMappingRepository is the repository for
// ExternalAssetOwnerTransferJournalEntryMapping.
type ExternalAssetOwnerTransferJournalEntryMappingRepository interface {
	JpaRepository[*ExternalAssetOwnerTransferJournalEntryMapping, int64]
	JpaSpecificationExecutor[*ExternalAssetOwnerTransferJournalEntryMapping]

	FindByTransferID(transferID int64, pageable *service.Pageable) (*service.Page[*ExternalAssetOwnerTransferJournalEntryMapping], error)
}
