package data

import (
	accountingdata "github.com/jbkolaka/fineract-go/accounting/pkg/accounting/journalentry/data"
	"github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/service"
)

// ExternalOwnerJournalEntryData holds an external asset owner and the page of
// journal entries associated with it.
type ExternalOwnerJournalEntryData struct {
	OwnerData        *ExternalTransferOwnerData                      `json:"ownerData"`
	JournalEntryData *service.Page[*accountingdata.JournalEntryData] `json:"journalEntryData"`
}
