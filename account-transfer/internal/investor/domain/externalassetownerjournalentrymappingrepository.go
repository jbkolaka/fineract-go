package domain

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// ExternalAssetOwnerJournalEntryMappingRepository is the repository for
// ExternalAssetOwnerJournalEntryMapping.
type ExternalAssetOwnerJournalEntryMappingRepository interface {
	JpaRepository[*ExternalAssetOwnerJournalEntryMapping, int64]
	JpaSpecificationExecutor[*ExternalAssetOwnerJournalEntryMapping]

	FindByExternalOwnerID(ownerExternalID *domain.ExternalID, pageRequest *service.Pageable) (*service.Page[*ExternalAssetOwnerJournalEntryMapping], error)
}
