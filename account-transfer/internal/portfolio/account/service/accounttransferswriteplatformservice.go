// Source: fineract-core/src/main/java/org/apache/fineract/portfolio/account/service/AccountTransfersWritePlatformService.java
package service

import (
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// AccountTransfersWritePlatformService mirrors
// org.apache.fineract.portfolio.account.service.AccountTransfersWritePlatformService.
type AccountTransfersWritePlatformService interface {
	Create(command core.JsonCommand) (*core.CommandProcessingResult, error)
	ReverseTransfersWithFromAccountType(accountNumber int64, accountType account.PortfolioAccountType) error
	TransferFunds(accountTransferDTO data.AccountTransferDTO) (int64, error)
	ReverseAllTransactions(accountID int64, accountType account.PortfolioAccountType) error
	RefundByTransfer(command core.JsonCommand) (*core.CommandProcessingResult, error)
	ReverseTransfersWithFromAccountTransactions(fromTransactionIDs []int64, accountType account.PortfolioAccountType) error
	ReverseTransfersWithToAccountTransactions(toTransactionIDs []int64, accountType account.PortfolioAccountType) error
	RepayLoanWithTopup(accountTransferDTO data.AccountTransferDTO) (int64, error)
	Undo(command core.JsonCommand) (*core.CommandProcessingResult, error)
}
