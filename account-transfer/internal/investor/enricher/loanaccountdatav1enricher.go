package enricher

import (
	"reflect"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/infrastructure/event/external/service/serialization/mapper/support"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
)

// LoanAccountDataV1Enricher enriches LoanAccountDataV1 with active external
// asset owner transfer information.
type LoanAccountDataV1Enricher struct {
	externalAssetOwnerTransferRepository domain.ExternalAssetOwnerTransferRepository
	externalIDMapper                     support.ExternalIDMapper
	avroDateTimeMapper                   support.AvroDateTimeMapper
}

func NewLoanAccountDataV1Enricher(
	externalAssetOwnerTransferRepository domain.ExternalAssetOwnerTransferRepository,
	externalIDMapper support.ExternalIDMapper,
	avroDateTimeMapper support.AvroDateTimeMapper,
) *LoanAccountDataV1Enricher {
	return &LoanAccountDataV1Enricher{
		externalAssetOwnerTransferRepository: externalAssetOwnerTransferRepository,
		externalIDMapper:                     externalIDMapper,
		avroDateTimeMapper:                   avroDateTimeMapper,
	}
}

var _ service.DataEnricher[*avroloan.LoanAccountDataV1] = (*LoanAccountDataV1Enricher)(nil)

func (e *LoanAccountDataV1Enricher) DataType() reflect.Type {
	return reflect.TypeOf(avroloan.LoanAccountDataV1{})
}

func (e *LoanAccountDataV1Enricher) Enrich(data *avroloan.LoanAccountDataV1) error {
	transfer, err := e.externalAssetOwnerTransferRepository.FindActiveByLoanID(data.ID())
	if err != nil {
		return err
	}
	if transfer != nil {
		transferOwnerExternalID := transfer.Owner().ExternalID()
		data.SetExternalOwnerID(e.externalIDMapper.MapExternalID(transferOwnerExternalID))
		data.SetSettlementDate(e.avroDateTimeMapper.MapLocalDate(transfer.SettlementDate()))
		data.SetPurchasePriceRatio(transfer.PurchasePriceRatio())
		if data.Charges() != nil {
			for _, charge := range data.Charges() {
				charge.SetExternalOwnerID(e.externalIDMapper.MapExternalID(transferOwnerExternalID))
			}
		}
	}
	return nil
}
