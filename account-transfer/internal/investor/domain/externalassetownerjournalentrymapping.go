package domain

import (
	"github.com/jbkolaka/fineract-go/accounting/pkg/accounting/journalentry/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/domain"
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
