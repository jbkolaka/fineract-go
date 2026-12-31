// Source: fineract-core/src/main/java/org/apache/fineract/portfolio/account/service/PortfolioAccountReadPlatformService.java
package service

import (
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data"
)

// PortfolioAccountReadPlatformService mirrors
// org.apache.fineract.portfolio.account.service.PortfolioAccountReadPlatformService.
type PortfolioAccountReadPlatformService interface {
	RetrieveOne(accountID int64, accountTypeID int) (*data.PortfolioAccountData, error)
	RetrieveOneWithCurrency(accountID int64, accountTypeID int, currencyCode string) (*data.PortfolioAccountData, error)
	RetrieveAllForLookup(portfolioAccountDTO data.PortfolioAccountDTO) ([]data.PortfolioAccountData, error)
	RetrieveOneByPaidInAdvance(accountID int64, accountTypeID int) (*data.PortfolioAccountData, error)
}
