package service

import (
	"strings"

	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data/attribute"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/service"
)

// DelayedSettlementAttributeServiceImpl implements DelayedSettlementAttributeService.
type DelayedSettlementAttributeServiceImpl struct {
	externalAssetOwnerLoanAttributesReadService ExternalAssetOwnerLoanAttributesReadService
	externalAssetOwnerTransferRepository        investordomain.ExternalAssetOwnerTransferRepository
}

func NewDelayedSettlementAttributeServiceImpl(
	externalAssetOwnerLoanAttributesReadService ExternalAssetOwnerLoanAttributesReadService,
	externalAssetOwnerTransferRepository investordomain.ExternalAssetOwnerTransferRepository,
) *DelayedSettlementAttributeServiceImpl {
	return &DelayedSettlementAttributeServiceImpl{
		externalAssetOwnerLoanAttributesReadService: externalAssetOwnerLoanAttributesReadService,
		externalAssetOwnerTransferRepository:        externalAssetOwnerTransferRepository,
	}
}

var _ DelayedSettlementAttributeService = (*DelayedSettlementAttributeServiceImpl)(nil)

func (s *DelayedSettlementAttributeServiceImpl) IsEnabled(loanID, loanProductID int64) (bool, error) {
	// values stored before validation became case sensitive may be lower case
	value, err := s.externalAssetOwnerLoanAttributesReadService.ResolveAttributeValue(loanID, loanProductID, attribute.SettlementModelDelayedSettlement.AttributeKey())
	if err != nil {
		return false, err
	}
	if value == nil {
		return false, nil
	}
	return strings.EqualFold(attribute.SettlementModelDelayedSettlement.AttributeValue(), *value), nil
}

func (s *DelayedSettlementAttributeServiceImpl) IsSaleUnderDelayedSettlement(saleTransfer *investordomain.ExternalAssetOwnerTransfer) (bool, error) {
	if investordata.ExternalTransferStatusPendingIntermediate == saleTransfer.Status() {
		return true, nil
	}
	transfers, err := s.externalAssetOwnerTransferRepository.FindAllByLoanIDAndStatusInAndEffectiveDateTo(
		saleTransfer.LoanID(),
		[]investordata.ExternalTransferStatus{investordata.ExternalTransferStatusActiveIntermediate},
		service.FutureDate99991231,
	)
	if err != nil {
		return false, err
	}
	return len(transfers) > 0, nil
}
