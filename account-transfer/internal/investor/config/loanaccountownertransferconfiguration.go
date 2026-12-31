package config

import (
	investorservice "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/service"
)

// LoanAccountOwnerTransferConfiguration wires the loan transferability service.
//
// In Java this is a Spring @Configuration class; in Go it is a plain provider
// function that builds the service from its dependencies.
type LoanAccountOwnerTransferConfiguration struct{}

// NewLoanTransferabilityService is the Go equivalent of the @Bean method
// annotated with @ConditionalOnMissingBean(LoanTransferabilityService.class).
// The "conditional on missing bean" semantics are the caller's responsibility:
// only call this if no LoanTransferabilityService has already been registered
// in the DI container.
func (c *LoanAccountOwnerTransferConfiguration) NewLoanTransferabilityService(
	delayedSettlementAttributeService investorservice.DelayedSettlementAttributeService,
) investorservice.LoanTransferabilityService {
	return investorservice.NewLoanTransferabilityServiceImpl(delayedSettlementAttributeService)
}
