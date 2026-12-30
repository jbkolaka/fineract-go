package service

import (
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
)

// ExternalAssetOwnersTransferMapper maps ExternalAssetOwnerTransfer and
// ExternalAssetOwner entities to their DTO counterparts.
//
// In Java this is a MapStruct @Mapper interface; MapStruct generates the
// implementation at compile time. Go has no annotation processor, so this is a
// plain mapper struct with explicit field mapping.
type ExternalAssetOwnersTransferMapper struct{}

func NewExternalAssetOwnersTransferMapper() *ExternalAssetOwnersTransferMapper {
	return &ExternalAssetOwnersTransferMapper{}
}

// MapTransfer maps an ExternalAssetOwnerTransfer to an ExternalTransferData.
//
// Field mapping (mirroring the @Mapping annotations):
//   - TransferID              ← source.ID
//   - Owner                   ← source.Owner
//   - Loan.LoanID             ← source.LoanID
//   - Loan.ExternalID         ← source.ExternalLoanID
//   - TransferExternalID      ← source.ExternalID
//   - TransferExternalGroupID ← source.ExternalGroupID
//   - EffectiveFrom           ← source.EffectiveDateFrom
//   - EffectiveTo             ← source.EffectiveDateTo
//   - PurchasePriceRatio      ← source.PurchasePriceRatio
//   - SettlementDate          ← source.SettlementDate
//   - Status                  ← source.Status
//   - PreviousOwner           ← source.PreviousOwner
//   - Details                 ← source.ExternalAssetOwnerTransferDetails
func (m *ExternalAssetOwnersTransferMapper) MapTransfer(source *investordomain.ExternalAssetOwnerTransfer) *investordata.ExternalTransferData {
	if source == nil {
		return nil
	}
	return &investordata.ExternalTransferData{
		TransferID:              source.ID,
		Owner:                   m.MapOwner(source.Owner),
		PreviousOwner:           m.MapOwner(source.PreviousOwner),
		Loan:                    m.mapLoan(source),
		Details:                 m.MapDetails(source.ExternalAssetOwnerTransferDetails),
		TransferExternalID:      valueOrEmpty(source.ExternalID),
		TransferExternalGroupID: valueOrEmpty(source.ExternalGroupID),
		PurchasePriceRatio:      source.PurchasePriceRatio,
		SettlementDate:          &source.SettlementDate,
		Status:                  source.Status,
		SubStatus:               source.SubStatus,
		EffectiveFrom:           &source.EffectiveDateFrom,
		EffectiveTo:             &source.EffectiveDateTo,
	}
}

func (m *ExternalAssetOwnersTransferMapper) MapOwner(source *investordomain.ExternalAssetOwner) *investordata.ExternalTransferOwnerData {
	if source == nil {
		return nil
	}
	return &investordata.ExternalTransferOwnerData{
		ExternalID: source.ExternalID.Value(),
		ID:         &source.ID,
	}
}

func (m *ExternalAssetOwnersTransferMapper) MapOwners(source []*investordomain.ExternalAssetOwner) []*investordata.ExternalTransferOwnerData {
	result := make([]*investordata.ExternalTransferOwnerData, 0, len(source))
	for _, owner := range source {
		result = append(result, m.MapOwner(owner))
	}
	return result
}

// MapDetails maps an ExternalAssetOwnerTransferDetails to an
// ExternalTransferDataDetails, with the source "id" mapped to "detailsId".
func (m *ExternalAssetOwnersTransferMapper) MapDetails(details *investordomain.ExternalAssetOwnerTransferDetails) *investordata.ExternalTransferDataDetails {
	if details == nil {
		return nil
	}
	return &investordata.ExternalTransferDataDetails{
		DetailsID:                      details.ID,
		TotalOutstanding:               details.TotalOutstanding,
		TotalPrincipalOutstanding:      details.TotalPrincipalOutstanding,
		TotalInterestOutstanding:       details.TotalInterestOutstanding,
		TotalFeeChargesOutstanding:     details.TotalFeeChargesOutstanding,
		TotalPenaltyChargesOutstanding: details.TotalPenaltyChargesOutstanding,
		TotalOverpaid:                  details.TotalOverpaid,
	}
}

func (m *ExternalAssetOwnersTransferMapper) mapLoan(source *investordomain.ExternalAssetOwnerTransfer) *investordata.ExternalTransferLoanData {
	return &investordata.ExternalTransferLoanData{
		LoanID:     source.LoanID,
		ExternalID: valueOrEmpty(source.ExternalLoanID),
	}
}

func valueOrEmpty(externalID *coredomain.ExternalID) string {
	if externalID == nil {
		return ""
	}
	return externalID.Value()
}
