package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
)

// ExternalAssetOwnerLoanAttributesReadServiceImpl implements
// ExternalAssetOwnerLoanAttributesReadService.
type ExternalAssetOwnerLoanAttributesReadServiceImpl struct {
	snapshotRepository               investordomain.ExternalAssetOwnerLoanAttributeSnapshotRepository
	loanProductAttributesReadService ExternalAssetOwnerLoanProductAttributesReadService
	loanRepository                   loandomain.LoanRepository
}

func NewExternalAssetOwnerLoanAttributesReadServiceImpl(
	snapshotRepository investordomain.ExternalAssetOwnerLoanAttributeSnapshotRepository,
	loanProductAttributesReadService ExternalAssetOwnerLoanProductAttributesReadService,
	loanRepository loandomain.LoanRepository,
) *ExternalAssetOwnerLoanAttributesReadServiceImpl {
	return &ExternalAssetOwnerLoanAttributesReadServiceImpl{
		snapshotRepository:               snapshotRepository,
		loanProductAttributesReadService: loanProductAttributesReadService,
		loanRepository:                   loanRepository,
	}
}

var _ ExternalAssetOwnerLoanAttributesReadService = (*ExternalAssetOwnerLoanAttributesReadServiceImpl)(nil)

func (s *ExternalAssetOwnerLoanAttributesReadServiceImpl) ResolveAttributeValue(loanID, loanProductID int64, attributeKey string) (*string, error) {
	if loanID != 0 {
		loanLevelAttribute, err := s.snapshotRepository.FindLoanLevelAttributeValue(loanID, attributeKey)
		if err != nil {
			return nil, err
		}
		if loanLevelAttribute != nil {
			if loanLevelAttribute.AttributeValue != nil {
				return loanLevelAttribute.AttributeValue, nil
			}
			return s.resolveLoanProductAttributeValue(loanProductID, attributeKey)
		}
	}
	return s.resolveLoanProductAttributeValue(loanProductID, attributeKey)
}

func (s *ExternalAssetOwnerLoanAttributesReadServiceImpl) RetrieveLoanAttributes(loanID int64) (*investordata.ExternalAssetOwnerLoanAttributesData, error) {
	loan, err := s.loanRepository.FindLoanDataForExternalTransferByLoanID(loanID)
	if err != nil {
		return nil, err
	}
	if loan == nil {
		return nil, loandomain.NewLoanNotFoundException(loanID)
	}
	loanExternalID := valueOrNil(loan.ExternalID())
	snapshot, err := s.snapshotRepository.FindByLoanID(loanID)
	if err != nil {
		return nil, err
	}
	if snapshot != nil {
		return toExternalAssetOwnerLoanAttributesData(loanID, loanExternalID, snapshot), nil
	}
	return investordata.NewExternalAssetOwnerLoanAttributesData(loanID, loanExternalID, false, nil, []investordata.ExternalAssetOwnerLoanAttributeData{}), nil
}

func (s *ExternalAssetOwnerLoanAttributesReadServiceImpl) resolveLoanProductAttributeValue(loanProductID int64, attributeKey string) (*string, error) {
	if loanProductID == 0 {
		return nil, nil
	}
	page, err := s.loanProductAttributesReadService.RetrieveAllLoanProductAttributesByLoanProductID(loanProductID, attributeKey)
	if err != nil {
		return nil, err
	}
	items := page.PageItems()
	if len(items) == 0 {
		return nil, nil
	}
	value := items[0].AttributeValue
	return &value, nil
}

func toExternalAssetOwnerLoanAttributesData(loanID int64, loanExternalID *string, snapshot *investordomain.ExternalAssetOwnerLoanAttributeSnapshot) *investordata.ExternalAssetOwnerLoanAttributesData {
	attributes := make([]investordata.ExternalAssetOwnerLoanAttributeData, 0, len(snapshot.Attributes()))
	for _, attr := range snapshot.Attributes() {
		attributes = append(attributes, investordata.NewExternalAssetOwnerLoanAttributeData(attr.AttributeKey(), attr.AttributeValue()))
	}
	return investordata.NewExternalAssetOwnerLoanAttributesData(loanID, loanExternalID, true, &snapshot.ExternalAssetOwnerTransferID(), attributes)
}

func valueOrNil(externalID *domain.ExternalID) *string {
	if externalID == nil {
		return nil
	}
	v := externalID.Value()
	return &v
}
