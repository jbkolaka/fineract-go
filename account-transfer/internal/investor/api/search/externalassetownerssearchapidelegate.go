package search

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/service/search"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/service/search/domain"
)

// ExternalAssetOwnersSearchApiDelegate delegates search requests to the
// ExternalAssetOwnerSearchService.
type ExternalAssetOwnersSearchApiDelegate struct {
	externalAssetOwnerSearchService search.ExternalAssetOwnerSearchService
}

func NewExternalAssetOwnersSearchApiDelegate(externalAssetOwnerSearchService search.ExternalAssetOwnerSearchService) *ExternalAssetOwnersSearchApiDelegate {
	return &ExternalAssetOwnersSearchApiDelegate{
		externalAssetOwnerSearchService: externalAssetOwnerSearchService,
	}
}

var _ ExternalAssetOwnersSearchApi = (*ExternalAssetOwnersSearchApiDelegate)(nil)

func (d *ExternalAssetOwnersSearchApiDelegate) SearchInvestorData(
	request service.PagedRequest[domain.ExternalAssetOwnerSearchRequest],
) (*service.Page[data.ExternalTransferData], error) {
	return d.externalAssetOwnerSearchService.SearchInvestorData(request)
}
