package search

import (
	"time"

	"github.com/shopspring/decimal"
)

// SearchedExternalAssetOwner is a read-model row for a searched external asset
// owner transfer.
type SearchedExternalAssetOwner struct {
	TransferID              int64                                  `json:"transferId"`
	LoanID                  int64                                  `json:"loanId"`
	ExternalLoanID          *coredomain.ExternalID                 `json:"externalLoanId"`
	Owner                   *coredomain.ExternalID                 `json:"owner"`
	TransferExternalID      *coredomain.ExternalID                 `json:"transferExternalId"`
	TransferExternalGroupID *coredomain.ExternalID                 `json:"transferExternalGroupId"`
	Status                  investordata.ExternalTransferStatus    `json:"status"`
	SubStatus               investordata.ExternalTransferSubStatus `json:"subStatus"`
	PurchasePriceRatio      string                                 `json:"purchasePriceRatio"`
	SettlementDate          *time.Time                             `json:"settlementDate"`
	EffectiveFrom           *time.Time                             `json:"effectiveFrom"`
	EffectiveTo             *time.Time                             `json:"effectiveTo"`
	DetailsID               *int64                                 `json:"detailsId"`
	TotalOutstanding        decimal.Decimal                        `json:"totalOutstanding"`
	PrincipalOutstanding    decimal.Decimal                        `json:"principalOutstanding"`
	InterestOutstanding     decimal.Decimal                        `json:"interestOutstanding"`
	FeeOutstanding          decimal.Decimal                        `json:"feeOutstanding"`
	PenaltyOutstanding      decimal.Decimal                        `json:"penaltyOutstanding"`
	TotalOverpaid           decimal.Decimal                        `json:"totalOverpaid"`
}

func NewSearchedExternalAssetOwner(
	transferID int64,
	loanID int64,
	externalLoanID *coredomain.ExternalID,
	owner *coredomain.ExternalID,
	transferExternalID *coredomain.ExternalID,
	transferExternalGroupID *coredomain.ExternalID,
	status investordata.ExternalTransferStatus,
	subStatus investordata.ExternalTransferSubStatus,
	purchasePriceRatio string,
	settlementDate, effectiveFrom, effectiveTo *time.Time,
	detailsID *int64,
	totalOutstanding, principalOutstanding, interestOutstanding,
	feeOutstanding, penaltyOutstanding, totalOverpaid decimal.Decimal,
) *SearchedExternalAssetOwner {
	return &SearchedExternalAssetOwner{
		TransferID:              transferID,
		LoanID:                  loanID,
		ExternalLoanID:          externalLoanID,
		Owner:                   owner,
		TransferExternalID:      transferExternalID,
		TransferExternalGroupID: transferExternalGroupID,
		Status:                  status,
		SubStatus:               subStatus,
		PurchasePriceRatio:      purchasePriceRatio,
		SettlementDate:          settlementDate,
		EffectiveFrom:           effectiveFrom,
		EffectiveTo:             effectiveTo,
		DetailsID:               detailsID,
		TotalOutstanding:        totalOutstanding,
		PrincipalOutstanding:    principalOutstanding,
		InterestOutstanding:     interestOutstanding,
		FeeOutstanding:          feeOutstanding,
		PenaltyOutstanding:      penaltyOutstanding,
		TotalOverpaid:           totalOverpaid,
	}
}
