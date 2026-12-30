package search

import (
	"errors"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain/search"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/service/search/mapper"
)

// ExternalAssetOwnerSearchService implements the search service for external
// asset owner transfers.
type ExternalAssetOwnerSearchService struct {
	externalAssetOwnerRepository       search.SearchingExternalAssetOwnerRepository
	externalAssetOwnerSearchDataMapper *mapper.ExternalAssetOwnerSearchDataMapper
}

func NewExternalAssetOwnerSearchService(
	externalAssetOwnerRepository search.SearchingExternalAssetOwnerRepository,
	externalAssetOwnerSearchDataMapper *mapper.ExternalAssetOwnerSearchDataMapper,
) *ExternalAssetOwnerSearchService {
	return &ExternalAssetOwnerSearchService{
		externalAssetOwnerRepository:       externalAssetOwnerRepository,
		externalAssetOwnerSearchDataMapper: externalAssetOwnerSearchDataMapper,
	}
}

// SearchInvestorData searches external asset owner transfers.
//
// In Java this is annotated with @Transactional(readOnly = true); in Go the
// read-only transaction boundary is managed by the caller (e.g. a middleware or
// the repository layer), so it is not represented here.
func (s *ExternalAssetOwnerSearchService) SearchInvestorData(
	searchRequest service.PagedRequest[searchdomain.ExternalAssetOwnerSearchRequest],
) (*service.Page[*investordata.ExternalTransferData], error) {
	if err := validateTextSearchRequest(searchRequest); err != nil {
		return nil, err
	}
	return s.executeSearch(searchRequest)
}

func validateTextSearchRequest(searchRequest service.PagedRequest[searchdomain.ExternalAssetOwnerSearchRequest]) error {
	if searchRequest == nil {
		return errors.New("searchRequest must not be null")
	}
	return nil
}

func (s *ExternalAssetOwnerSearchService) executeSearch(
	searchRequest service.PagedRequest[searchdomain.ExternalAssetOwnerSearchRequest],
) (*service.Page[*investordata.ExternalTransferData], error) {
	page, err := s.externalAssetOwnerRepository.SearchInvestorData(searchRequest)
	if err != nil {
		return nil, err
	}
	result := &service.Page[*investordata.ExternalTransferData]{
		Content: make([]*investordata.ExternalTransferData, 0, len(page.Content)),
	}
	for _, item := range page.Content {
		result.Content = append(result.Content, s.externalAssetOwnerSearchDataMapper.Map(item))
	}
	// copy page metadata (totalElements, totalPages, number, size, ...)
	result.TotalElements = page.TotalElements
	result.TotalPages = page.TotalPages
	result.Number = page.Number
	result.Size = page.Size
	return result, nil
}
