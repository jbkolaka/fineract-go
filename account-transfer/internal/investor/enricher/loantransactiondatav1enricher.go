package enricher

import (
	"log"
	"reflect"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/infrastructure/event/external/service/serialization/mapper/support"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/service"
	"github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
)

// LoanTransactionDataV1Enricher enriches LoanTransactionDataV1 with the active
// external asset owner's external ID, unless the transaction type is excluded
// for its loan product.
type LoanTransactionDataV1Enricher struct {
	externalAssetOwnerTransferRepository domain.ExternalAssetOwnerTransferRepository
	externalIDMapper                     support.ExternalIDMapper
	excludedTransactionTypesService      investorservice.ExcludedTransactionTypesService
	loanRepository                       loandomain.LoanRepository
}

func NewLoanTransactionDataV1Enricher(
	externalAssetOwnerTransferRepository domain.ExternalAssetOwnerTransferRepository,
	externalIDMapper support.ExternalIDMapper,
	excludedTransactionTypesService investorservice.ExcludedTransactionTypesService,
	loanRepository loandomain.LoanRepository,
) *LoanTransactionDataV1Enricher {
	return &LoanTransactionDataV1Enricher{
		externalAssetOwnerTransferRepository: externalAssetOwnerTransferRepository,
		externalIDMapper:                     externalIDMapper,
		excludedTransactionTypesService:      excludedTransactionTypesService,
		loanRepository:                       loanRepository,
	}
}

var _ service.DataEnricher[*avroloan.LoanTransactionDataV1] = (*LoanTransactionDataV1Enricher)(nil)

func (e *LoanTransactionDataV1Enricher) DataType() reflect.Type {
	return reflect.TypeOf(avroloan.LoanTransactionDataV1{})
}

func (e *LoanTransactionDataV1Enricher) Enrich(data *avroloan.LoanTransactionDataV1) error {
	owner, err := e.externalAssetOwnerTransferRepository.FindActiveOwnerByLoanID(data.LoanID())
	if err != nil {
		return err
	}
	if owner != nil {
		e.setExternalOwnerIDUnlessExcluded(data, owner)
	}
	return nil
}

func (e *LoanTransactionDataV1Enricher) setExternalOwnerIDUnlessExcluded(data *avroloan.LoanTransactionDataV1, owner *investordomain.ExternalAssetOwner) {
	if e.isExcluded(data) {
		log.Printf("debug: Skipping external asset owner attribution of loan transaction %d: transaction type is excluded for its loan product", data.ID())
		return
	}
	data.SetExternalOwnerID(e.externalIDMapper.MapExternalID(owner.ExternalID()))
}

// isExcluded: Any record we cannot confidently classify falls back to the
// previous behaviour of attributing it to the active owner. This runs while the
// surrounding transaction is being committed, so it must never throw.
func (e *LoanTransactionDataV1Enricher) isExcluded(data *avroloan.LoanTransactionDataV1) bool {
	if data.Type() == nil || data.Type().ID() == nil {
		log.Printf("warn: Loan transaction %d has no resolvable transaction type, attributing it to the active external asset owner", data.ID())
		return false
	}
	transactionType := loandomain.LoanTransactionTypeFromInt(data.Type().ID())
	if loandomain.LoanTransactionTypeInvalid == transactionType {
		log.Printf("warn: Loan transaction %d has unmappable transaction type id %d, attributing it to the active external asset owner",
			data.ID(), *data.Type().ID())
		return false
	}
	loanProductID := e.loanRepository.FindLoanProductIDByLoanID(data.LoanID())
	if loanProductID == nil {
		log.Printf("warn: Could not resolve the loan product of loan %d, attributing its transaction %d to the active external asset owner",
			data.LoanID(), data.ID())
		return false
	}
	return e.excludedTransactionTypesService.IsExcluded(data.LoanID(), *loanProductID, transactionType)
}
