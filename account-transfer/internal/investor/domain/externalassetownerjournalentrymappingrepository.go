package domain

import (
	"github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/service"
)

// ExternalAssetOwnerJournalEntryMappingRepository is the repository for
// ExternalAssetOwnerJournalEntryMapping.
type ExternalAssetOwnerJournalEntryMappingRepository interface {
	JpaRepository[*ExternalAssetOwnerJournalEntryMapping, int64]
	JpaSpecificationExecutor[*ExternalAssetOwnerJournalEntryMapping]

	FindByExternalOwnerID(ownerExternalID *domain.ExternalID, pageRequest *service.Pageable) (*service.Page[*ExternalAssetOwnerJournalEntryMapping], error)
}
