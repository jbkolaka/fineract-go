package domain

import (
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/journalentry/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
)

// ExternalAssetOwnerTransferJournalEntryMapping maps a journal entry to a transfer.
type ExternalAssetOwnerTransferJournalEntryMapping struct {
	domain.AbstractAuditableWithUTCDateTimeCustom

	JournalEntry  *journalentrydomain.JournalEntry
	OwnerTransfer *ExternalAssetOwnerTransfer
}

func NewExternalAssetOwnerTransferJournalEntryMapping() *ExternalAssetOwnerTransferJournalEntryMapping {
	return &ExternalAssetOwnerTransferJournalEntryMapping{}
}
