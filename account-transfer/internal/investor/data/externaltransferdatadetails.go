package data

import "github.com/shopspring/decimal"

// ExternalTransferDataDetails holds the financial details of an external asset
// owner transfer.
type ExternalTransferDataDetails struct {
	DetailsID                      int64           `json:"detailsId"`
	TotalOutstanding               decimal.Decimal `json:"totalOutstanding"`
	TotalPrincipalOutstanding      decimal.Decimal `json:"totalPrincipalOutstanding"`
	TotalInterestOutstanding       decimal.Decimal `json:"totalInterestOutstanding"`
	TotalFeeChargesOutstanding     decimal.Decimal `json:"totalFeeChargesOutstanding"`
	TotalPenaltyChargesOutstanding decimal.Decimal `json:"totalPenaltyChargesOutstanding"`
	TotalOverpaid                  decimal.Decimal `json:"totalOverpaid"`
}

func NewExternalTransferDataDetails(
	detailsID int64,
	totalOutstanding decimal.Decimal,
	totalPrincipalOutstanding decimal.Decimal,
	totalInterestOutstanding decimal.Decimal,
	totalFeeChargesOutstanding decimal.Decimal,
	totalPenaltyChargesOutstanding decimal.Decimal,
	totalOverpaid decimal.Decimal,
) *ExternalTransferDataDetails {
	return &ExternalTransferDataDetails{
		DetailsID:                      detailsID,
		TotalOutstanding:               totalOutstanding,
		TotalPrincipalOutstanding:      totalPrincipalOutstanding,
		TotalInterestOutstanding:       totalInterestOutstanding,
		TotalFeeChargesOutstanding:     totalFeeChargesOutstanding,
		TotalPenaltyChargesOutstanding: totalPenaltyChargesOutstanding,
		TotalOverpaid:                  totalOverpaid,
	}
}
