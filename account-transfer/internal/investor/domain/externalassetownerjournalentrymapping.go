package domain

import (
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/journalentry/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
)

// ExternalAssetOwnerJournalEntryMapping maps a journal entry to an external asset owner.
type ExternalAssetOwnerJournalEntryMapping struct {
	domain.AbstractAuditableWithUTCDateTimeCustom

	JournalEntry *journalentrydomain.JournalEntry
	Owner        *ExternalAssetOwner
}

func NewExternalAssetOwnerJournalEntryMapping() *ExternalAssetOwnerJournalEntryMapping {
	return &ExternalAssetOwnerJournalEntryMapping{}
}
