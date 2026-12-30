package enricher

import (
	"reflect"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// LoanTransactionAdjustmentDataV1Enricher enriches LoanTransactionAdjustmentDataV1
// by delegating to LoanTransactionDataV1Enricher for both the transaction to
// adjust and the new transaction detail.
type LoanTransactionAdjustmentDataV1Enricher struct {
	loanTransactionDataV1Enricher *LoanTransactionDataV1Enricher
}

func NewLoanTransactionAdjustmentDataV1Enricher(
	loanTransactionDataV1Enricher *LoanTransactionDataV1Enricher,
) *LoanTransactionAdjustmentDataV1Enricher {
	return &LoanTransactionAdjustmentDataV1Enricher{
		loanTransactionDataV1Enricher: loanTransactionDataV1Enricher,
	}
}

var _ service.DataEnricher[*avroloan.LoanTransactionAdjustmentDataV1] = (*LoanTransactionAdjustmentDataV1Enricher)(nil)

func (e *LoanTransactionAdjustmentDataV1Enricher) DataType() reflect.Type {
	return reflect.TypeOf(avroloan.LoanTransactionAdjustmentDataV1{})
}

func (e *LoanTransactionAdjustmentDataV1Enricher) Enrich(data *avroloan.LoanTransactionAdjustmentDataV1) error {
	if data.TransactionToAdjust() != nil {
		if err := e.loanTransactionDataV1Enricher.Enrich(data.TransactionToAdjust()); err != nil {
			return err
		}
	}
	if data.NewTransactionDetail() != nil {
		if err := e.loanTransactionDataV1Enricher.Enrich(data.NewTransactionDetail()); err != nil {
			return err
		}
	}
	return nil
}
