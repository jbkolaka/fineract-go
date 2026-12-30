package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
)

// ExternalAssetOwnersReadService reads external asset owner data.
type ExternalAssetOwnersReadService interface {
	RetrieveTransferData(loanID int64, externalLoanID, externalTransferID string, offset, limit *int) (*service.Page[*investordata.ExternalTransferData], error)
	RetrieveTransferDataByID(transferID int64) (*investordata.ExternalTransferData, error)
	RetrieveActiveTransferData(loanID *int64, externalLoanID, transferExternalID string) (*investordata.ExternalTransferData, error)
	RetrieveJournalEntriesOfTransfer(transferID int64, offset, limit *int) (*investordata.ExternalOwnerTransferJournalEntryData, error)
	RetrieveJournalEntriesOfOwner(ownerExternalID string, offset, limit *int) (*investordata.ExternalOwnerJournalEntryData, error)
	RetrieveFirstTransferByExternalID(externalTransferID *domain.ExternalID) (*investordata.ExternalTransferData, error)
	RetrieveLastTransferIDByExternalID(externalTransferID *domain.ExternalID) (int64, error)
	RetrieveAllExternalOwners() ([]*investordata.ExternalTransferOwnerData, error)
}
