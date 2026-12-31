// Source: fineract-core/src/main/java/org/apache/fineract/portfolio/account/service/AccountAssociationsReadPlatformService.java
package service

import (
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data"
)

// AccountAssociationsReadPlatformService mirrors
// org.apache.fineract.portfolio.account.service.AccountAssociationsReadPlatformService.
type AccountAssociationsReadPlatformService interface {
	RetriveLoanLinkedAssociation(loanID int64) (*data.PortfolioAccountData, error)
	IsLinkedWithAnyActiveAccount(savingsID int64) (bool, error)
	RetriveSavingsLinkedAssociation(savingsID int64) (*data.PortfolioAccountData, error)
	RetriveLoanAssociations(loanID int64, associationType int) ([]data.AccountAssociationsData, error)
	RetriveSavingsAccount(savingsID int64) (*data.PortfolioAccountData, error)
}
