package enricher

import (
	"reflect"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/infrastructure/event/external/service/serialization/mapper/support"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
)

// LoanChargeDataV1Enricher enriches LoanChargeDataV1 with the active external
// asset owner's external ID.
type LoanChargeDataV1Enricher struct {
	externalAssetOwnerTransferRepository domain.ExternalAssetOwnerTransferRepository
	externalIDMapper                     support.ExternalIDMapper
}

func NewLoanChargeDataV1Enricher(
	externalAssetOwnerTransferRepository domain.ExternalAssetOwnerTransferRepository,
	externalIDMapper support.ExternalIDMapper,
) *LoanChargeDataV1Enricher {
	return &LoanChargeDataV1Enricher{
		externalAssetOwnerTransferRepository: externalAssetOwnerTransferRepository,
		externalIDMapper:                     externalIDMapper,
	}
}

var _ service.DataEnricher[*avroloan.LoanChargeDataV1] = (*LoanChargeDataV1Enricher)(nil)

func (e *LoanChargeDataV1Enricher) DataType() reflect.Type {
	return reflect.TypeOf(avroloan.LoanChargeDataV1{})
}

func (e *LoanChargeDataV1Enricher) Enrich(data *avroloan.LoanChargeDataV1) error {
	owner, err := e.externalAssetOwnerTransferRepository.FindActiveOwnerByLoanID(data.LoanID())
	if err != nil {
		return err
	}
	if owner != nil {
		data.SetExternalOwnerID(e.externalIDMapper.MapExternalID(owner.ExternalID()))
	}
	return nil
}
