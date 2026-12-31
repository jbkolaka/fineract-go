package domain

import (
	"github.com/jbkolaka/fineract-go/accounting/pkg/accounting/journalentry/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/domain"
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
