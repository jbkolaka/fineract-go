// Source: fineract-core/src/main/java/org/apache/fineract/portfolio/account/service/AccountTransfersReadPlatformService.java
package service

import (
	"time"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data"
)

// AccountTransfersReadPlatformService mirrors
// org.apache.fineract.portfolio.account.service.AccountTransfersReadPlatformService.
type AccountTransfersReadPlatformService interface {
	RetrieveTemplate(fromOfficeID, fromClientID, fromAccountID *int64, fromAccountType *int, toOfficeID, toClientID, toAccountID *int64, toAccountType *int) (*data.AccountTransferData, error)
	RetrieveAll(searchParameters data.SearchParameters, accountDetailID *int64) (*data.Page[data.AccountTransferData], error)
	RetrieveOne(transferID int64) (*data.AccountTransferData, error)
	IsAccountTransfer(transactionID int64, accountType account.PortfolioAccountType) (bool, error)
	RetrieveByStandingInstruction(id int64, searchParameters data.SearchParameters) (*data.Page[data.AccountTransferData], error)
	FetchPostInterestTransactionIDs(accountID int64) ([]int64, error)
	FetchPostInterestTransactionIDsWithPivotDate(accountID int64, pivotDate time.Time) ([]int64, error)
	RetrieveRefundByTransferTemplate(fromOfficeID, fromClientID, fromAccountID *int64, fromAccountType *int, toOfficeID, toClientID, toAccountID *int64, toAccountType *int) (*data.AccountTransferData, error)
	GetTotalTransactionAmount(accountID int64, accountType int, transactionDate time.Time) (float64, error)
}
