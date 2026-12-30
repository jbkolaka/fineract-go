package mapper

import (
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	searchdomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain/search"
)

// ExternalAssetOwnerSearchDataMapper maps a SearchedExternalAssetOwner to an
// ExternalTransferData.
//
// In Java this is a MapStruct @Mapper interface; MapStruct generates the
// implementation at compile time. Go has no annotation processor, so this
// becomes a plain mapper struct with a Map method that performs the field
// mapping explicitly (the default methods below are the @Named helper methods
// from the Java interface).
type ExternalAssetOwnerSearchDataMapper struct{}

func NewExternalAssetOwnerSearchDataMapper() *ExternalAssetOwnerSearchDataMapper {
	return &ExternalAssetOwnerSearchDataMapper{}
}

// Map converts a SearchedExternalAssetOwner to an ExternalTransferData.
//
// Field mapping (mirroring the @Mapping annotations):
//   - Owner         ← toOwner(source)
//   - Loan          ← toLoanExternalID(source)
//   - TransferExternalID ← toTransferExternalID(source)
//   - Status        ← toStatus(source)
//   - SubStatus     ← toSubStatus(source)
//   - Details       ← toDetails(source)
//   - PreviousOwner ← ignored (not set)
func (m *ExternalAssetOwnerSearchDataMapper) Map(source *searchdomain.SearchedExternalAssetOwner) *investordata.ExternalTransferData {
	if source == nil {
		return nil
	}
	return &investordata.ExternalTransferData{
		TransferID:              source.TransferID,
		Owner:                   m.toOwner(source),
		PreviousOwner:           nil,
		Loan:                    m.toLoanExternalID(source),
		Details:                 m.toDetails(source),
		TransferExternalID:      m.toTransferExternalID(source),
		TransferExternalGroupID: valueOrEmpty(source.TransferExternalGroupID),
		PurchasePriceRatio:      source.PurchasePriceRatio,
		SettlementDate:          source.SettlementDate,
		Status:                  m.toStatus(source),
		SubStatus:               m.toSubStatus(source),
		EffectiveFrom:           source.EffectiveFrom,
		EffectiveTo:             source.EffectiveTo,
	}
}

func (m *ExternalAssetOwnerSearchDataMapper) toTransferExternalID(source *searchdomain.SearchedExternalAssetOwner) string {
	return source.TransferExternalID.Value()
}

func (m *ExternalAssetOwnerSearchDataMapper) toLoanExternalID(source *searchdomain.SearchedExternalAssetOwner) *investordata.ExternalTransferLoanData {
	return &investordata.ExternalTransferLoanData{
		LoanID:     source.LoanID,
		ExternalID: source.ExternalLoanID.Value(),
	}
}

func (m *ExternalAssetOwnerSearchDataMapper) toOwner(source *searchdomain.SearchedExternalAssetOwner) *investordata.ExternalTransferOwnerData {
	return &investordata.ExternalTransferOwnerData{
		ExternalID: source.Owner.Value(),
	}
}

func (m *ExternalAssetOwnerSearchDataMapper) toStatus(source *searchdomain.SearchedExternalAssetOwner) investordata.ExternalTransferStatus {
	return source.Status
}

func (m *ExternalAssetOwnerSearchDataMapper) toSubStatus(source *searchdomain.SearchedExternalAssetOwner) investordata.ExternalTransferSubStatus {
	return source.SubStatus
}

func (m *ExternalAssetOwnerSearchDataMapper) toDetails(source *searchdomain.SearchedExternalAssetOwner) *investordata.ExternalTransferDataDetails {
	if source.DetailsID == nil {
		return nil
	}
	return &investordata.ExternalTransferDataDetails{
		DetailsID:                      *source.DetailsID,
		TotalOutstanding:               source.TotalOutstanding,
		TotalPrincipalOutstanding:      source.PrincipalOutstanding,
		TotalInterestOutstanding:       source.InterestOutstanding,
		TotalFeeChargesOutstanding:     source.FeeOutstanding,
		TotalPenaltyChargesOutstanding: source.PenaltyOutstanding,
		TotalOverpaid:                  source.TotalOverpaid,
	}
}

func valueOrEmpty(externalID *coredomain.ExternalID) string {
	if externalID == nil {
		return ""
	}
	return externalID.Value()
}
