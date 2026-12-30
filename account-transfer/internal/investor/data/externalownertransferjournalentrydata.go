package data

import (
	accountingdata "github.com/jbkolaka/fineract-go/accounting/internal/accounting/journalentry/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// ExternalOwnerTransferJournalEntryData holds an external asset owner transfer
// and the page of journal entries associated with it.
type ExternalOwnerTransferJournalEntryData struct {
	TransferData     *ExternalTransferData                           `json:"transferData"`
	JournalEntryData *service.Page[*accountingdata.JournalEntryData] `json:"journalEntryData"`
}
