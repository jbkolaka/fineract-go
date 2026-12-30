package service

import (
	journalentrydomain "github.com/jbkolaka/fineract-go/accounting/internal/accounting/journalentry/domain"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
)

// AccountingService handles accounting for external asset owner transfers.
type AccountingService interface {
	CreateJournalEntriesForSaleAssetTransfer(loan *loandomain.Loan, transfer *investordomain.ExternalAssetOwnerTransfer, previousOwner *investordomain.ExternalAssetOwner) error
	CreateJournalEntriesForBuybackAssetTransfer(loan *loandomain.Loan, transfer *investordomain.ExternalAssetOwnerTransfer) error
	CreateMappingToOwner(owner *investordomain.ExternalAssetOwner, journalEntry *journalentrydomain.JournalEntry) error
}
