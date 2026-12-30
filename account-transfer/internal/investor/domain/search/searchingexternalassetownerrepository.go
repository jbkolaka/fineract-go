package search

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// SearchingExternalAssetOwnerRepository is the repository contract for searching
// external asset owner transfers.
type SearchingExternalAssetOwnerRepository interface {
	SearchInvestorData(searchRequest service.PagedRequest[searchdomain.ExternalAssetOwnerSearchRequest]) (*service.Page[*SearchedExternalAssetOwner], error)
}
