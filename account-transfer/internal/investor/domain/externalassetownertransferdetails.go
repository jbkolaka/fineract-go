package domain

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/shopspring/decimal"
)

// ExternalAssetOwnerTransferDetails holds the financial details of a transfer.
type ExternalAssetOwnerTransferDetails struct {
	domain.AbstractAuditableWithUTCDateTimeCustom

	ExternalAssetOwnerTransfer     *ExternalAssetOwnerTransfer
	TotalOutstanding               decimal.Decimal
	TotalPrincipalOutstanding      decimal.Decimal
	TotalInterestOutstanding       decimal.Decimal
	TotalFeeChargesOutstanding     decimal.Decimal
	TotalPenaltyChargesOutstanding decimal.Decimal
	TotalOverpaid                  decimal.Decimal
}

func NewExternalAssetOwnerTransferDetails() *ExternalAssetOwnerTransferDetails {
	return &ExternalAssetOwnerTransferDetails{}
}

func (d *ExternalAssetOwnerTransferDetails) SetTotalPrincipalOutstanding(totalPrincipalOutstanding *decimal.Decimal) {
	d.TotalPrincipalOutstanding = orZero(totalPrincipalOutstanding)
	d.updateTotalOutstanding()
}

func (d *ExternalAssetOwnerTransferDetails) SetTotalInterestOutstanding(totalInterestOutstanding *decimal.Decimal) {
	d.TotalInterestOutstanding = orZero(totalInterestOutstanding)
	d.updateTotalOutstanding()
}

func (d *ExternalAssetOwnerTransferDetails) SetTotalFeeChargesOutstanding(totalFeeChargesOutstanding *decimal.Decimal) {
	d.TotalFeeChargesOutstanding = orZero(totalFeeChargesOutstanding)
	d.updateTotalOutstanding()
}

func (d *ExternalAssetOwnerTransferDetails) SetTotalPenaltyChargesOutstanding(totalPenaltyChargesOutstanding *decimal.Decimal) {
	d.TotalPenaltyChargesOutstanding = orZero(totalPenaltyChargesOutstanding)
	d.updateTotalOutstanding()
}

func (d *ExternalAssetOwnerTransferDetails) updateTotalOutstanding() {
	d.TotalOutstanding = service.Add(
		d.TotalPrincipalOutstanding,
		d.TotalInterestOutstanding,
		d.TotalFeeChargesOutstanding,
		d.TotalPenaltyChargesOutstanding,
	)
}

func (d *ExternalAssetOwnerTransferDetails) SetTotalOverpaid(totalOverpaid *decimal.Decimal) {
	d.TotalOverpaid = orZero(totalOverpaid)
}

func orZero(v *decimal.Decimal) decimal.Decimal {
	if v == nil {
		return decimal.Zero
	}
	return *v
}
