package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/jbkolaka/fineract-go/identity-access/internal/infrastructure/security/service"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/calendar/service"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/client/exception"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/group/data"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/group/exception"
	"github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/service"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/note/data"
	"github.com/jbkolaka/fineract-go/savings-shares/internal/portfolio/savings/service"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/transfer/api"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/transfer/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/transfer/exception"
)

type TransferWritePlatformServiceJpaRepositoryImpl struct {
	clientRepositoryWrapper                clientdomain.ClientRepositoryWrapper
	officeRepository                       officedomain.OfficeRepositoryWrapper
	calendarInstanceRepository             calendardomain.CalendarInstanceRepository
	groupRepository                        groupdomain.GroupRepositoryWrapper
	loanWritePlatformService               loanservice.LoanWritePlatformService
	savingsAccountWritePlatformService     savingsservice.SavingsAccountWritePlatformService
	loanRepositoryWrapper                  loandomain.LoanRepositoryWrapper
	savingsAccountRepositoryWrapper        savingsdomain.SavingsAccountRepositoryWrapper
	transfersDataValidator                 transferdata.TransfersDataValidator
	staffRepositoryWrapper                 staffdomain.StaffRepositoryWrapper
	clientTransferDetailsRepositoryWrapper clientdomain.ClientTransferDetailsRepositoryWrapper
	context                                securityservice.PlatformSecurityContext
	loanOfficerService                     loanservice.LoanOfficerService
	eventPublisher                         service.TransactionBoundApplicationEventPublisher
}

func NewTransferWritePlatformServiceJpaRepositoryImpl(
	clientRepositoryWrapper clientdomain.ClientRepositoryWrapper,
	officeRepository officedomain.OfficeRepositoryWrapper,
	calendarInstanceRepository calendardomain.CalendarInstanceRepository,
	groupRepository groupdomain.GroupRepositoryWrapper,
	loanWritePlatformService loanservice.LoanWritePlatformService,
	savingsAccountWritePlatformService savingsservice.SavingsAccountWritePlatformService,
	loanRepositoryWrapper loandomain.LoanRepositoryWrapper,
	savingsAccountRepositoryWrapper savingsdomain.SavingsAccountRepositoryWrapper,
	transfersDataValidator transferdata.TransfersDataValidator,
	staffRepositoryWrapper staffdomain.StaffRepositoryWrapper,
	clientTransferDetailsRepositoryWrapper clientdomain.ClientTransferDetailsRepositoryWrapper,
	context securityservice.PlatformSecurityContext,
	loanOfficerService loanservice.LoanOfficerService,
	eventPublisher service.TransactionBoundApplicationEventPublisher,
) *TransferWritePlatformServiceJpaRepositoryImpl {
	return &TransferWritePlatformServiceJpaRepositoryImpl{
		clientRepositoryWrapper:                clientRepositoryWrapper,
		officeRepository:                       officeRepository,
		calendarInstanceRepository:             calendarInstanceRepository,
		groupRepository:                        groupRepository,
		loanWritePlatformService:               loanWritePlatformService,
		savingsAccountWritePlatformService:     savingsAccountWritePlatformService,
		loanRepositoryWrapper:                  loanRepositoryWrapper,
		savingsAccountRepositoryWrapper:        savingsAccountRepositoryWrapper,
		transfersDataValidator:                 transfersDataValidator,
		staffRepositoryWrapper:                 staffRepositoryWrapper,
		clientTransferDetailsRepositoryWrapper: clientTransferDetailsRepositoryWrapper,
		context:                                context,
		loanOfficerService:                     loanOfficerService,
		eventPublisher:                         eventPublisher,
	}
}

var _ TransferWritePlatformService = (*TransferWritePlatformServiceJpaRepositoryImpl)(nil)

func (s *TransferWritePlatformServiceJpaRepositoryImpl) TransferClientsBetweenGroups(request *groupdata.GroupTransferClientsRequest) (*groupdata.GroupCommandResponse, error) {
	sourceGroupID := request.GroupID()
	sourceGroup, err := s.groupRepository.FindOneWithNotFoundDetection(sourceGroupID)
	if err != nil {
		return nil, err
	}
	destinationGroupID := request.DestinationGroupID()
	destinationGroup, err := s.groupRepository.FindOneWithNotFoundDetection(destinationGroupID)
	if err != nil {
		return nil, err
	}
	var staff *staffdomain.Staff
	sourceOffice := sourceGroup.Office()
	if request.StaffID() != nil {
		staff, err = s.staffRepositoryWrapper.FindByOfficeHierarchyWithNotFoundDetection(*request.StaffID(), sourceOffice.Hierarchy())
		if err != nil {
			return nil, err
		}
	}

	clients, err := s.assembleListOfClients(request.Clients())
	if err != nil {
		return nil, err
	}

	if sourceGroupID == destinationGroupID {
		return nil, transferexception.NewTransferNotSupportedException(
			transferexception.TransferNotSupportedReasonSourceAndDestinationGroupCannotBeSame,
			sourceGroupID, destinationGroupID)
	}

	// Do not allow bulk client transfers across branches
	if sourceOffice.ID() != destinationGroup.Office().ID() {
		return nil, transferexception.NewTransferNotSupportedException(
			transferexception.TransferNotSupportedReasonBulkClientTransferAcrossBranches,
			sourceGroupID, destinationGroupID)
	}

	for _, client := range clients {
		if err := s.transferClientBetweenGroups(sourceGroup, client, destinationGroup, request.InheritDestinationGroupLoanOfficer(), staff); err != nil {
			return nil, err
		}
	}

	return groupdata.NewGroupCommandResponseBuilder().ResourceID(sourceGroupID).Build(), nil
}

func (s *TransferWritePlatformServiceJpaRepositoryImpl) transferClientBetweenGroups(
	sourceGroup *groupdomain.Group, client *clientdomain.Client,
	destinationGroup *groupdomain.Group, inheritDestinationGroupLoanOfficer *bool, newLoanOfficer *staffdomain.Staff,
) error {
	// validate that the client is present in this group
	if !sourceGroup.HasClientAsMember(client) {
		return groupexception.NewClientNotInGroupException(client.ID(), sourceGroup.ID())
	}
	// Is client active?
	if client.IsNotActive() {
		return clientexception.NewClientHasBeenClosedException(client.ID())
	}

	sourceGroupCalendarInstance, err := s.calendarInstanceRepository.FindByEntityIDAndEntityTypeIDAndCalendarTypeID(
		sourceGroup.ID(), calendardomain.CalendarEntityTypeGroups.Value(), calendardomain.CalendarTypeCollection.Value())
	if err != nil {
		return err
	}

	activeLoanStatuses := []loandomain.LoanStatus{
		loandomain.LoanStatusSubmittedAndPendingApproval,
		loandomain.LoanStatusApproved,
		loandomain.LoanStatusActive,
	}
	activeLoanCalendarInstances, err := s.calendarInstanceRepository.FindCalendarInstancesForLoansByGroupIDAndClientIDAndStatuses(
		sourceGroup.ID(), client.ID(), activeLoanStatuses)
	if err != nil {
		return err
	}

	if sourceGroupCalendarInstance != nil && len(activeLoanCalendarInstances) > 0 {
		destinationGroupCalendarInstance, err := s.calendarInstanceRepository.FindByEntityIDAndEntityTypeIDAndCalendarTypeID(
			destinationGroup.ID(), calendardomain.CalendarEntityTypeGroups.Value(), calendardomain.CalendarTypeCollection.Value())
		if err != nil {
			return err
		}

		if destinationGroupCalendarInstance == nil {
			return transferexception.NewTransferNotSupportedException(
				transferexception.TransferNotSupportedReasonDestinationGroupHasNoMeeting, destinationGroup.ID())
		}

		sourceGroupCalendar := sourceGroupCalendarInstance.Calendar()
		destinationGroupCalendar := destinationGroupCalendarInstance.Calendar()

		if !(calendarservice.IsFrequencySame(sourceGroupCalendar.Recurrence(), destinationGroupCalendar.Recurrence()) &&
			calendarservice.IsIntervalSame(sourceGroupCalendar.Recurrence(), destinationGroupCalendar.Recurrence())) {
			return transferexception.NewTransferNotSupportedException(
				transferexception.TransferNotSupportedReasonDestinationGroupMeetingFrequencyMismatch,
				sourceGroup.ID(), destinationGroup.ID())
		}

		for _, calendarInstance := range activeLoanCalendarInstances {
			calendarInstance.UpdateCalendar(destinationGroupCalendar)
			if err := s.calendarInstanceRepository.SaveAndFlush(calendarInstance); err != nil {
				return err
			}
		}
		if err := s.loanWritePlatformService.ApplyMeetingDateChanges(destinationGroupCalendar, activeLoanCalendarInstances); err != nil {
			return err
		}
	}

	destinationGroupLoanOfficer := destinationGroup.Staff()

	if sourceGroup.ID() == destinationGroup.ID() && newLoanOfficer != nil {
		client.UpdateStaff(newLoanOfficer)
	} else if destinationGroupLoanOfficer != nil {
		client.UpdateStaff(destinationGroupLoanOfficer)
	}

	client.Groups().Add(destinationGroup)
	if err := s.clientRepositoryWrapper.SaveAndFlush(client); err != nil {
		return err
	}

	allClientJLGLoans, err := s.loanRepositoryWrapper.FindByClientIDAndGroupID(client.ID(), sourceGroup.ID())
	if err != nil {
		return err
	}
	for _, loan := range allClientJLGLoans {
		if loan.Status().IsActiveOrAwaitingApprovalOrDisbursal() {
			loan.UpdateGroup(destinationGroup)
			if inheritDestinationGroupLoanOfficer != nil && *inheritDestinationGroupLoanOfficer && destinationGroupLoanOfficer != nil {
				if err := s.loanOfficerService.ReassignLoanOfficer(loan, destinationGroupLoanOfficer, service.GetBusinessLocalDate()); err != nil {
					return err
				}
			} else if newLoanOfficer != nil {
				if err := s.loanOfficerService.ReassignLoanOfficer(loan, newLoanOfficer, service.GetBusinessLocalDate()); err != nil {
					return err
				}
			}
			if err := s.loanRepositoryWrapper.SaveAndFlush(loan); err != nil {
				return err
			}
		}
	}

	if sourceGroup.ID() != destinationGroup.ID() {
		client.Groups().Remove(sourceGroup)
	}
	return nil
}

func (s *TransferWritePlatformServiceJpaRepositoryImpl) ProposeAndAcceptClientTransfer(clientID int64, jsonCommand *api.JsonCommand) (*data.CommandProcessingResult, error) {
	if err := s.transfersDataValidator.ValidateForProposeAndAcceptClientTransfer(jsonCommand.JSON()); err != nil {
		return nil, err
	}

	destinationOfficeID := jsonCommand.LongValueOfParameterNamed(transferapi.DestinationOfficeIDParamName)
	office, err := s.officeRepository.FindOneWithNotFoundDetection(destinationOfficeID)
	if err != nil {
		return nil, err
	}
	client, err := s.clientRepositoryWrapper.FindOneWithNotFoundDetection(clientID, true)
	if err != nil {
		return nil, err
	}
	if err := s.handleClientTransferLifecycleEvent(client, office, transferservice.TransferEventTypeProposal, jsonCommand); err != nil {
		return nil, err
	}
	if err := s.clientRepositoryWrapper.SaveAndFlush(client); err != nil {
		return nil, err
	}
	if err := s.handleClientTransferLifecycleEvent(client, client.TransferToOffice(), transferservice.TransferEventTypeAcceptance, jsonCommand); err != nil {
		return nil, err
	}
	if err := s.clientRepositoryWrapper.SaveAndFlush(client); err != nil {
		return nil, err
	}

	return data.NewCommandProcessingResultBuilder().
		WithClientID(clientID).
		WithEntityID(clientID).
		Build(), nil
}

func (s *TransferWritePlatformServiceJpaRepositoryImpl) ProposeClientTransfer(clientID int64, jsonCommand *api.JsonCommand) (*data.CommandProcessingResult, error) {
	if err := s.transfersDataValidator.ValidateForProposeClientTransfer(jsonCommand.JSON()); err != nil {
		return nil, err
	}

	destinationOfficeID := jsonCommand.LongValueOfParameterNamed(transferapi.DestinationOfficeIDParamName)
	office, err := s.officeRepository.FindOneWithNotFoundDetection(destinationOfficeID)
	if err != nil {
		return nil, err
	}
	client, err := s.clientRepositoryWrapper.FindOneWithNotFoundDetection(clientID)
	if err != nil {
		return nil, err
	}
	if client.Office().ID() == destinationOfficeID {
		return nil, exception.NewGeneralPlatformDomainRuleException(
			transferapi.TransferClientToSameOfficeException,
			transferapi.TransferClientToSameOfficeExceptionMessage,
			office.Name())
	}
	if err := s.handleClientTransferLifecycleEvent(client, office, transferservice.TransferEventTypeProposal, jsonCommand); err != nil {
		return nil, err
	}
	if err := s.clientRepositoryWrapper.SaveAndFlush(client); err != nil {
		return nil, err
	}
	return data.NewCommandProcessingResultBuilder().
		WithClientID(clientID).
		WithEntityID(clientID).
		Build(), nil
}

func (s *TransferWritePlatformServiceJpaRepositoryImpl) AcceptClientTransfer(clientID int64, jsonCommand *api.JsonCommand) (*data.CommandProcessingResult, error) {
	if err := s.transfersDataValidator.ValidateForAcceptClientTransfer(jsonCommand.JSON()); err != nil {
		return nil, err
	}
	client, err := s.clientRepositoryWrapper.FindOneWithNotFoundDetection(clientID, true)
	if err != nil {
		return nil, err
	}
	if err := s.validateClientAwaitingTransferAcceptance(client); err != nil {
		return nil, err
	}
	if err := s.handleClientTransferLifecycleEvent(client, client.TransferToOffice(), transferservice.TransferEventTypeAcceptance, jsonCommand); err != nil {
		return nil, err
	}
	if err := s.clientRepositoryWrapper.SaveAndFlush(client); err != nil {
		return nil, err
	}

	return data.NewCommandProcessingResultBuilder().
		WithClientID(clientID).
		WithEntityID(clientID).
		Build(), nil
}

func (s *TransferWritePlatformServiceJpaRepositoryImpl) WithdrawClientTransfer(clientID int64, jsonCommand *api.JsonCommand) (*data.CommandProcessingResult, error) {
	if err := s.transfersDataValidator.ValidateForWithdrawClientTransfer(jsonCommand.JSON()); err != nil {
		return nil, err
	}
	client, err := s.clientRepositoryWrapper.FindOneWithNotFoundDetection(clientID)
	if err != nil {
		return nil, err
	}
	if err := s.validateClientAwaitingTransferAcceptanceOnHold(client); err != nil {
		return nil, err
	}
	if err := s.handleClientTransferLifecycleEvent(client, client.Office(), transferservice.TransferEventTypeWithdrawal, jsonCommand); err != nil {
		return nil, err
	}
	if err := s.clientRepositoryWrapper.SaveAndFlush(client); err != nil {
		return nil, err
	}
	return data.NewCommandProcessingResultBuilder().
		WithClientID(clientID).
		WithEntityID(clientID).
		Build(), nil
}

func (s *TransferWritePlatformServiceJpaRepositoryImpl) RejectClientTransfer(clientID int64, jsonCommand *api.JsonCommand) (*data.CommandProcessingResult, error) {
	if err := s.transfersDataValidator.ValidateForRejectClientTransfer(jsonCommand.JSON()); err != nil {
		return nil, err
	}
	client, err := s.clientRepositoryWrapper.FindOneWithNotFoundDetection(clientID)
	if err != nil {
		return nil, err
	}
	if err := s.handleClientTransferLifecycleEvent(client, client.Office(), transferservice.TransferEventTypeRejection, jsonCommand); err != nil {
		return nil, err
	}
	if err := s.clientRepositoryWrapper.SaveAndFlush(client); err != nil {
		return nil, err
	}

	return data.NewCommandProcessingResultBuilder().
		WithClientID(clientID).
		WithEntityID(clientID).
		Build(), nil
}

func (s *TransferWritePlatformServiceJpaRepositoryImpl) handleClientTransferLifecycleEvent(
	client *clientdomain.Client, destinationOffice *officedomain.Office,
	transferEventType transferservice.TransferEventType, jsonCommand *api.JsonCommand,
) error {
	// Get destination loan officer if exists
	var staff *staffdomain.Staff
	var destinationGroup *groupdomain.Group
	staffID := jsonCommand.LongValueOfParameterNamed(transferapi.NewStaffIDParamName)
	destinationGroupID := jsonCommand.LongValueOfParameterNamed(transferapi.DestinationGroupIDParamName)
	transferDate := jsonCommand.LocalDateValueOfParameterNamed(transferapi.TransferDate)

	if staffID != nil {
		var err error
		staff, err = s.staffRepositoryWrapper.FindByOfficeHierarchyWithNotFoundDetection(staffID, destinationOffice.Hierarchy())
		if err != nil {
			return err
		}
	}
	if transferEventType.IsAcceptance() && destinationGroupID != nil {
		var err error
		destinationGroup, err = s.groupRepository.FindByOfficeWithNotFoundDetection(destinationGroupID, destinationOffice)
		if err != nil {
			return err
		}
	}

	// Handle Active Loans
	if s.loanRepositoryWrapper.DoNonClosedLoanAccountsExistForClient(client.ID()) {
		loans, err := s.loanRepositoryWrapper.FindLoanByClientID(client.ID())
		if err != nil {
			return err
		}
		for _, loan := range loans {
			if loan.IsDisbursed() && !loan.IsClosed() {
				switch transferEventType {
				case transferservice.TransferEventTypeAcceptance:
					if err := s.loanWritePlatformService.AcceptLoanTransfer(loan, loan.LastUserTransactionDate(), destinationOffice, staff); err != nil {
						return err
					}
				case transferservice.TransferEventTypeProposal:
					if err := s.loanWritePlatformService.InitiateLoanTransfer(loan, transferDate); err != nil {
						return err
					}
				case transferservice.TransferEventTypeRejection:
					if err := s.loanWritePlatformService.RejectLoanTransfer(loan); err != nil {
						return err
					}
				case transferservice.TransferEventTypeWithdrawal:
					if err := s.loanWritePlatformService.WithdrawLoanTransfer(loan, loan.LastUserTransactionDate()); err != nil {
						return err
					}
				}
			}
		}
	}

	// Handle Active Savings
	if s.savingsAccountRepositoryWrapper.DoNonClosedSavingAccountsExistForClient(client.ID()) {
		accounts, err := s.savingsAccountRepositoryWrapper.FindSavingAccountByClientID(client.ID())
		if err != nil {
			return err
		}
		for _, savingsAccount := range accounts {
			if savingsAccount.IsActivated() && !savingsAccount.IsClosed() {
				switch transferEventType {
				case transferservice.TransferEventTypeAcceptance:
					if err := s.savingsAccountWritePlatformService.AcceptSavingsTransfer(savingsAccount, savingsAccount.RetrieveLastTransactionDate(), destinationOffice, staff); err != nil {
						return err
					}
				case transferservice.TransferEventTypeProposal:
					if err := s.savingsAccountWritePlatformService.InitiateSavingsTransfer(savingsAccount, transferDate); err != nil {
						return err
					}
				case transferservice.TransferEventTypeRejection:
					if err := s.savingsAccountWritePlatformService.RejectSavingsTransfer(savingsAccount); err != nil {
						return err
					}
				case transferservice.TransferEventTypeWithdrawal:
					if err := s.savingsAccountWritePlatformService.WithdrawSavingsTransfer(savingsAccount, savingsAccount.RetrieveLastTransactionDate()); err != nil {
						return err
					}
				}
			}
		}
	}

	switch transferEventType {
	case transferservice.TransferEventTypeAcceptance:
		client.SetStatus(clientdomain.ClientStatusActive.Value())
		client.UpdateTransferToOffice(nil)
		client.UpdateOffice(destinationOffice)
		client.UpdateOfficeJoiningDate(client.ProposedTransferDate())
		client.UpdateProposedTransferDate(nil)
		if client.Groups().Size() == 1 {
			if destinationGroup == nil {
				return transferexception.NewTransferNotSupportedException(
					transferexception.TransferNotSupportedReasonClientDestinationGroupNotSpecified, client.ID())
			} else if !destinationGroup.IsActive() {
				return groupexception.NewGroupNotActiveException(destinationGroup.ID())
			}
			if err := s.transferClientBetweenGroups(client.Groups().Iterator().Next(), client, destinationGroup, boolPtr(true), staff); err != nil {
				return err
			}
		} else if client.Groups().Size() == 0 && destinationGroup != nil {
			client.Groups().Add(destinationGroup)
			client.UpdateStaff(destinationGroup.Staff())
			if staff != nil {
				client.UpdateStaff(staff)
			}
		} else if destinationGroup == nil {
			if staff != nil {
				client.UpdateStaff(staff)
			}
		}
	case transferservice.TransferEventTypeProposal:
		client.SetStatus(clientdomain.ClientStatusTransferInProgress.Value())
		client.UpdateTransferToOffice(destinationOffice)
		client.UpdateProposedTransferDate(transferDate)
	case transferservice.TransferEventTypeRejection:
		client.SetStatus(clientdomain.ClientStatusTransferOnHold.Value())
		client.UpdateTransferToOffice(nil)
		client.UpdateProposedTransferDate(nil)
	case transferservice.TransferEventTypeWithdrawal:
		client.SetStatus(clientdomain.ClientStatusActive.Value())
		client.UpdateTransferToOffice(nil)
		client.UpdateProposedTransferDate(nil)
	}

	s.eventPublisher.PublishEvent(notedata.NewNoteCreateRequestBuilder().
		Type(notedomain.NoteTypeClient).
		ResourceID(client.ID()).
		Note(jsonCommand.StringValueOfParameterNamed("note")).
		Build())
	if err := s.clientTransferDetailsRepositoryWrapper.Save(
		clientdomain.ClientTransferDetailsInstance(
			client.ID(), client.Office().ID(), destinationOffice.ID(), transferDate,
			transferEventType.Value(), service.GetBusinessLocalDate(), s.context.AuthenticatedUser().ID()),
	); err != nil {
		return err
	}
	return nil
}

func (s *TransferWritePlatformServiceJpaRepositoryImpl) assembleListOfClients(requestedClients []groupdata.GroupTransferClientItem) ([]*clientdomain.Client, error) {
	var clients []*clientdomain.Client
	for _, item := range requestedClients {
		if item != nil && item.ID() != nil {
			c, err := s.clientRepositoryWrapper.FindOneWithNotFoundDetection(*item.ID())
			if err != nil {
				return nil, err
			}
			clients = append(clients, c)
		}
	}
	return clients, nil
}

func (s *TransferWritePlatformServiceJpaRepositoryImpl) validateClientAwaitingTransferAcceptance(client *clientdomain.Client) error {
	if !client.IsTransferInProgress() {
		return transferexception.NewClientNotAwaitingTransferApprovalException(client.ID())
	}
	return nil
}

func (s *TransferWritePlatformServiceJpaRepositoryImpl) validateClientAwaitingTransferAcceptanceOnHold(client *clientdomain.Client) error {
	if !client.IsTransferInProgressOrOnHold() {
		return transferexception.NewClientNotAwaitingTransferApprovalOrOnHoldException(client.ID())
	}
	return nil
}

func boolPtr(b bool) *bool { return &b }
