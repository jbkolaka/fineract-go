package domain

import (
	"github.com/jbkolaka/fineract-go/notifications-events/internal/infrastructure/event/business/domain"
	"github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
)

// InvestorBusinessEvent is the abstract base for investor business events.
type InvestorBusinessEvent struct {
	domain.AbstractBusinessEvent[*ExternalAssetOwnerTransfer]

	Loan *loandomain.Loan
}

const investorBusinessEventCategory = "Investor"

func NewInvestorBusinessEvent(value *ExternalAssetOwnerTransfer, loan *loandomain.Loan) *InvestorBusinessEvent {
	return &InvestorBusinessEvent{
		AbstractBusinessEvent: domain.NewAbstractBusinessEvent(value),
		Loan:                  loan,
	}
}

func (e *InvestorBusinessEvent) Category() string {
	return investorBusinessEventCategory
}

func (e *InvestorBusinessEvent) AggregateRootID() int64 {
	return e.Loan.ID()
}
