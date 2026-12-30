package search

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/service/search/domain"
)

// ExternalAssetOwnersSearchApi defines search operations for external asset owners.
type ExternalAssetOwnersSearchApi interface {
	SearchInvestorData(request service.PagedRequest[domain.ExternalAssetOwnerSearchRequest]) (*service.Page[data.ExternalTransferData], error)
}
