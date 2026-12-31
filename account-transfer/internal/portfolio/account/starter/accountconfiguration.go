// Source: fineract-provider/src/main/java/org/apache/fineract/portfolio/account/starter/AccountConfiguration.java
package starter

import (
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/mapper"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/service"
)

// AccountConfiguration mirrors org.apache.fineract.portfolio.account.starter.AccountConfiguration.
// In Go this wires account-transfer services explicitly instead of via Spring @Bean methods.
type AccountConfiguration struct{}

// NewAccountConfiguration creates an AccountConfiguration.
func NewAccountConfiguration() *AccountConfiguration {
	return &AccountConfiguration{}
}

// NewAccountTransfersMapper returns the default AccountTransfersMapper.
func (c *AccountConfiguration) NewAccountTransfersMapper() *mapper.AccountTransfersMapper {
	return mapper.NewAccountTransfersMapper()
}

// AccountAssociationsReadPlatformService returns the provided implementation (analogous to @ConditionalOnMissingBean).
func (c *AccountConfiguration) AccountAssociationsReadPlatformService(impl service.AccountAssociationsReadPlatformService) service.AccountAssociationsReadPlatformService {
	return impl
}

// AccountTransfersReadPlatformService returns the provided implementation.
func (c *AccountConfiguration) AccountTransfersReadPlatformService(impl service.AccountTransfersReadPlatformService) service.AccountTransfersReadPlatformService {
	return impl
}

// AccountTransfersWritePlatformService returns the provided implementation.
func (c *AccountConfiguration) AccountTransfersWritePlatformService(impl service.AccountTransfersWritePlatformService) service.AccountTransfersWritePlatformService {
	return impl
}

// PortfolioAccountReadPlatformService returns the provided implementation.
func (c *AccountConfiguration) PortfolioAccountReadPlatformService(impl service.PortfolioAccountReadPlatformService) service.PortfolioAccountReadPlatformService {
	return impl
}

// StandingInstructionHistoryReadService returns the provided implementation.
func (c *AccountConfiguration) StandingInstructionHistoryReadService(impl service.StandingInstructionHistoryReadService) service.StandingInstructionHistoryReadService {
	return impl
}

// StandingInstructionReadService returns the provided implementation.
func (c *AccountConfiguration) StandingInstructionReadService(impl service.StandingInstructionReadService) service.StandingInstructionReadService {
	return impl
}

// StandingInstructionWriteService returns the provided implementation.
func (c *AccountConfiguration) StandingInstructionWriteService(impl service.StandingInstructionWriteService) service.StandingInstructionWriteService {
	return impl
}
