package starter

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/jbkolaka/fineract-go/identity-access/internal/infrastructure/security/service"
	"github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/service"
	"github.com/jbkolaka/fineract-go/savings-shares/internal/portfolio/savings/service"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/transfer/service"
)

// TransferConfiguration wires the transfer write platform service.
// In Java this is a Spring @Configuration class; in Go it is a plain
// constructor function (or a wire provider) that builds the service from
// its dependencies.
type TransferConfiguration struct{}

// NewTransferWritePlatformService is the Go equivalent of the @Bean method
// annotated with @ConditionalOnMissingBean(TransferWritePlatformService.class).
// The "conditional on missing bean" semantics are the caller's responsibility:
// only call this if no TransferWritePlatformService has already been
// registered in the DI container.
func (c *TransferConfiguration) NewTransferWritePlatformService(
	clientRepositoryWrapper clientdomain.ClientRepositoryWrapper,
	officeRepository officedomain.OfficeRepositoryWrapper,
	calendarInstanceRepository calendardomain.CalendarInstanceRepository,
	loanWritePlatformService loanservice.LoanWritePlatformService,
	groupRepository groupdomain.GroupRepositoryWrapper,
	loanRepositoryWrapper loandomain.LoanRepositoryWrapper,
	transfersDataValidator transferdata.TransfersDataValidator,
	staffRepositoryWrapper staffdomain.StaffRepositoryWrapper,
	savingsAccountRepositoryWrapper savingsdomain.SavingsAccountRepositoryWrapper,
	savingsAccountWritePlatformService savingsservice.SavingsAccountWritePlatformService,
	clientTransferDetailsRepositoryWrapper clientdomain.ClientTransferDetailsRepositoryWrapper,
	context securityservice.PlatformSecurityContext,
	loanOfficerService loanservice.LoanOfficerService,
	eventPublisher service.TransactionBoundApplicationEventPublisher,
) transferservice.TransferWritePlatformService {
	return transferservice.NewTransferWritePlatformServiceJpaRepositoryImpl(
		clientRepositoryWrapper,
		officeRepository,
		calendarInstanceRepository,
		groupRepository,
		loanWritePlatformService,
		savingsAccountWritePlatformService,
		loanRepositoryWrapper,
		savingsAccountRepositoryWrapper,
		transfersDataValidator,
		staffRepositoryWrapper,
		clientTransferDetailsRepositoryWrapper,
		context,
		loanOfficerService,
		eventPublisher,
	)
}
