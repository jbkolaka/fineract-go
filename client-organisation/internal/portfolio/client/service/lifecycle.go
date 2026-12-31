package service

import (
	"context"
	"strconv"

	clientapi "github.com/jbkolaka/fineract-go/client-organisation/pkg/portfolio/client/api"
	clientdomain "github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/client/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

// ActivateClient mirrors ClientLifecycleWritePlatformService.activateClient.
func (s *ClientService) ActivateClient(ctx context.Context, user *security.AuthenticatedUser, clientID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("ACTIVATE_CLIENT"); err != nil {
		return nil, err
	}
	if err := s.validator.ValidateActivation(cmd); err != nil {
		return nil, err
	}

	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.store.Query.WithTx(tx)

	client, err := s.findClient(ctx, q, clientID)
	if err != nil {
		return nil, err
	}
	if err := user.ValidateAccessRights(client.OfficeHierarchy); err != nil {
		return nil, err
	}
	activationDate, err := cmd.LocalDate(clientapi.ActivationDateParamName)
	if err != nil {
		return nil, err
	}
	if err := client.RequireNotActive(activationDate); err != nil {
		return nil, err
	}
	office, err := s.loadOffice(ctx, q, client.OfficeID)
	if err != nil {
		return nil, err
	}
	if err := s.validator.ValidateClient(client.Fullname, client.Firstname, client.Middlename, client.Lastname,
		client.SubmittedOnDate, activationDate, client.ReopenedDate, office); err != nil {
		return nil, err
	}
	if err := client.Activate(currentUserID(user), activationDate); err != nil {
		return nil, err
	}
	if err := s.updateClientRow(ctx, q, client); err != nil {
		return nil, handleClientDataIntegrityIssues(cmd, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	result := &core.CommandProcessingResult{
		OfficeID:   core.Int64Ptr(client.OfficeID),
		ClientID:   core.Int64Ptr(clientID),
		ResourceID: core.Int64Ptr(clientID),
	}
	if !client.ExternalID.IsEmpty() {
		result.ResourceExternalID = client.ExternalID.GetValue()
	}
	return result, nil
}

// CloseClient mirrors ClientLifecycleWritePlatformService.closeClient.
func (s *ClientService) CloseClient(ctx context.Context, user *security.AuthenticatedUser, clientID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("CLOSE_CLIENT"); err != nil {
		return nil, err
	}
	if err := s.validator.ValidateClose(cmd); err != nil {
		return nil, err
	}

	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.store.Query.WithTx(tx)

	client, err := s.findClient(ctx, q, clientID)
	if err != nil {
		return nil, err
	}
	closureDate, err := cmd.LocalDate(clientapi.ClosureDateParamName)
	if err != nil {
		return nil, err
	}
	closureReasonID := cmd.ExtractLong(clientapi.ClosureReasonIDParamName)
	if closureReasonID == nil {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.client.closureReasonId.cannot.be.blank", "The parameter `closureReasonId` is mandatory.", "closureReasonId"),
		}}
	}
	if err := validateCodeValue(ctx, q, clientapi.ClientClosureReason, *closureReasonID); err != nil {
		return nil, err
	}
	if client.StatusValue().IsClosed() {
		return nil, &clientdomain.InvalidClientStateTransitionException{
			Action: "close", PostFix: "is.already.closed", DefaultUserMessage: "Client is already closed.",
		}
	} else if client.StatusValue().IsUnderTransfer() {
		return nil, &clientdomain.InvalidClientStateTransitionException{
			Action: "close", PostFix: "is.under.transfer", DefaultUserMessage: "Cannot Close a Client under Transfer",
		}
	}
	if client.IsNotPending() && client.ActivationDate != nil && closureDate != nil && client.ActivationDate.After(*closureDate) {
		return nil, &clientdomain.InvalidClientStateTransitionException{
			Action: "close", PostFix: "date.cannot.before.client.actvation.date",
			DefaultUserMessage: "The client closureDate cannot be before the client ActivationDate.",
			Args:               []any{closureDate, client.ActivationDate},
		}
	}

	client.Close(currentUserID(user), closureReasonID, closureDate)
	if err := s.updateClientRow(ctx, q, client); err != nil {
		return nil, handleClientDataIntegrityIssues(cmd, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	result := &core.CommandProcessingResult{
		ClientID:   core.Int64Ptr(clientID),
		ResourceID: core.Int64Ptr(clientID),
	}
	if !client.ExternalID.IsEmpty() {
		result.ResourceExternalID = client.ExternalID.GetValue()
	}
	return result, nil
}

// RejectClient mirrors ClientLifecycleWritePlatformService.rejectClient.
func (s *ClientService) RejectClient(ctx context.Context, user *security.AuthenticatedUser, clientID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("REJECT_CLIENT"); err != nil {
		return nil, err
	}
	if err := s.validator.ValidateRejection(cmd); err != nil {
		return nil, err
	}

	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.store.Query.WithTx(tx)

	client, err := s.findClient(ctx, q, clientID)
	if err != nil {
		return nil, err
	}
	rejectionDate, err := cmd.LocalDate(clientapi.RejectionDateParamName)
	if err != nil {
		return nil, err
	}
	rejectionReasonID := cmd.ExtractLong(clientapi.RejectionReasonIDParamName)
	if rejectionReasonID == nil {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.client.rejectionReasonId.cannot.be.blank", "The parameter `rejectionReasonId` is mandatory.", "rejectionReasonId"),
		}}
	}
	if err := validateCodeValue(ctx, q, clientapi.ClientRejectReason, *rejectionReasonID); err != nil {
		return nil, err
	}
	if client.IsNotPending() {
		return nil, &clientdomain.InvalidClientStateTransitionException{
			Action: "rejection", PostFix: "on.account.not.in.pending.activation.status",
			DefaultUserMessage: "Only clients pending activation may be withdrawn.",
			Args:               []any{rejectionDate, client.SubmittedOnDate},
		}
	}
	if client.SubmittedOnDate != nil && rejectionDate != nil && client.SubmittedOnDate.After(*rejectionDate) {
		return nil, &clientdomain.InvalidClientStateTransitionException{
			Action: "rejection", PostFix: "date.cannot.before.client.submitted.date",
			DefaultUserMessage: "The client rejection date cannot be before the client submitted date.",
			Args:               []any{rejectionDate, client.SubmittedOnDate},
		}
	}

	client.Reject(currentUserID(user), rejectionReasonID, rejectionDate)
	if err := s.updateClientRow(ctx, q, client); err != nil {
		return nil, handleClientDataIntegrityIssues(cmd, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	result := &core.CommandProcessingResult{
		ClientID:   core.Int64Ptr(clientID),
		ResourceID: core.Int64Ptr(clientID),
	}
	if !client.ExternalID.IsEmpty() {
		result.ResourceExternalID = client.ExternalID.GetValue()
	}
	return result, nil
}

// WithdrawClient mirrors ClientLifecycleWritePlatformService.withdrawClient.
func (s *ClientService) WithdrawClient(ctx context.Context, user *security.AuthenticatedUser, clientID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("WITHDRAW_CLIENT"); err != nil {
		return nil, err
	}
	if err := s.validator.ValidateWithdrawn(cmd); err != nil {
		return nil, err
	}

	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.store.Query.WithTx(tx)

	client, err := s.findClient(ctx, q, clientID)
	if err != nil {
		return nil, err
	}
	withdrawalDate, err := cmd.LocalDate(clientapi.WithdrawalDateParamName)
	if err != nil {
		return nil, err
	}
	withdrawalReasonID := cmd.ExtractLong(clientapi.WithdrawalReasonIDParamName)
	if withdrawalReasonID == nil {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.client.withdrawalReasonId.cannot.be.blank", "The parameter `withdrawalReasonId` is mandatory.", "withdrawalReasonId"),
		}}
	}
	if err := validateCodeValue(ctx, q, clientapi.ClientWithdrawReason, *withdrawalReasonID); err != nil {
		return nil, err
	}
	if client.IsNotPending() {
		return nil, &clientdomain.InvalidClientStateTransitionException{
			Action: "withdrawal", PostFix: "on.account.not.in.pending.activation.status",
			DefaultUserMessage: "Only clients pending activation may be withdrawn.",
			Args:               []any{withdrawalDate, client.SubmittedOnDate},
		}
	}
	if client.SubmittedOnDate != nil && withdrawalDate != nil && client.SubmittedOnDate.After(*withdrawalDate) {
		return nil, &clientdomain.InvalidClientStateTransitionException{
			Action: "withdrawal", PostFix: "date.cannot.before.client.submitted.date",
			DefaultUserMessage: "The client withdrawal date cannot be before the client submitted date.",
			Args:               []any{withdrawalDate, client.SubmittedOnDate},
		}
	}

	client.Withdraw(currentUserID(user), withdrawalReasonID, withdrawalDate)
	if err := s.updateClientRow(ctx, q, client); err != nil {
		return nil, handleClientDataIntegrityIssues(cmd, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	result := &core.CommandProcessingResult{
		ClientID:   core.Int64Ptr(clientID),
		ResourceID: core.Int64Ptr(clientID),
	}
	if !client.ExternalID.IsEmpty() {
		result.ResourceExternalID = client.ExternalID.GetValue()
	}
	return result, nil
}

// ReActivateClient mirrors ClientLifecycleWritePlatformService.reActivateClient.
func (s *ClientService) ReActivateClient(ctx context.Context, user *security.AuthenticatedUser, clientID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("REACTIVATE_CLIENT"); err != nil {
		return nil, err
	}
	if err := s.validator.ValidateReactivate(cmd); err != nil {
		return nil, err
	}

	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.store.Query.WithTx(tx)

	client, err := s.findClient(ctx, q, clientID)
	if err != nil {
		return nil, err
	}
	reactivateDate, err := cmd.LocalDate(clientapi.ReactivationDateParamName)
	if err != nil {
		return nil, err
	}
	if !client.IsClosed() {
		return nil, &clientdomain.InvalidClientStateTransitionException{
			Action: "reactivation", PostFix: "on.nonclosed.account",
			DefaultUserMessage: "only closed clients may be reactivated.",
		}
	} else if client.ClosureDate != nil && reactivateDate != nil && client.ClosureDate.After(*reactivateDate) {
		return nil, &clientdomain.InvalidClientStateTransitionException{
			Action: "reactivation", PostFix: "date.cannot.before.client.closed.date",
			DefaultUserMessage: "The client reactivation date cannot be before the client closed date.",
			Args:               []any{reactivateDate, client.ClosureDate},
		}
	}

	client.ReActivate(currentUserID(user), reactivateDate)
	if err := s.updateClientRow(ctx, q, client); err != nil {
		return nil, handleClientDataIntegrityIssues(cmd, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	result := &core.CommandProcessingResult{
		ClientID:   core.Int64Ptr(clientID),
		ResourceID: core.Int64Ptr(clientID),
	}
	if !client.ExternalID.IsEmpty() {
		result.ResourceExternalID = client.ExternalID.GetValue()
	}
	return result, nil
}

// UndoRejection mirrors ClientLifecycleWritePlatformService.undoRejection.
func (s *ClientService) UndoRejection(ctx context.Context, user *security.AuthenticatedUser, clientID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("UNDOREJECT_CLIENT"); err != nil {
		return nil, err
	}
	if err := s.validator.ValidateUndoRejection(cmd); err != nil {
		return nil, err
	}

	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.store.Query.WithTx(tx)

	client, err := s.findClient(ctx, q, clientID)
	if err != nil {
		return nil, err
	}
	undoRejectDate, err := cmd.LocalDate(clientapi.ReopenedDateParamName)
	if err != nil {
		return nil, err
	}
	if !client.IsRejected() {
		return nil, &clientdomain.InvalidClientStateTransitionException{
			Action: "undorejection", PostFix: "on.nonrejected.account",
			DefaultUserMessage: "only rejected clients may be reactivated.",
		}
	} else if client.RejectionDate != nil && undoRejectDate != nil && client.RejectionDate.After(*undoRejectDate) {
		return nil, &clientdomain.InvalidClientStateTransitionException{
			Action: "reopened", PostFix: "date.cannot.before.client.rejected.date",
			DefaultUserMessage: "The client reactivation date cannot be before the client rejected date.",
			Args:               []any{undoRejectDate, client.RejectionDate},
		}
	}

	client.ReOpened(currentUserID(user), undoRejectDate)
	if err := s.updateClientRow(ctx, q, client); err != nil {
		return nil, handleClientDataIntegrityIssues(cmd, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	result := &core.CommandProcessingResult{
		ClientID:   core.Int64Ptr(clientID),
		ResourceID: core.Int64Ptr(clientID),
	}
	if !client.ExternalID.IsEmpty() {
		result.ResourceExternalID = client.ExternalID.GetValue()
	}
	return result, nil
}

// UndoWithdrawal mirrors ClientLifecycleWritePlatformService.undoWithdrawal.
func (s *ClientService) UndoWithdrawal(ctx context.Context, user *security.AuthenticatedUser, clientID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("UNDOWITHDRAWAL_CLIENT"); err != nil {
		return nil, err
	}
	if err := s.validator.ValidateUndoWithdrawn(cmd); err != nil {
		return nil, err
	}

	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.store.Query.WithTx(tx)

	client, err := s.findClient(ctx, q, clientID)
	if err != nil {
		return nil, err
	}
	undoWithdrawalDate, err := cmd.LocalDate(clientapi.ReopenedDateParamName)
	if err != nil {
		return nil, err
	}
	if !client.IsWithdrawn() {
		return nil, &clientdomain.InvalidClientStateTransitionException{
			Action: "undoWithdrawal", PostFix: "on.nonwithdrawal.account",
			DefaultUserMessage: "only withdrawal clients may be reactivated.",
		}
	} else if client.WithdrawalDate != nil && undoWithdrawalDate != nil && client.WithdrawalDate.After(*undoWithdrawalDate) {
		return nil, &clientdomain.InvalidClientStateTransitionException{
			Action: "reopened", PostFix: "date.cannot.before.client.withdrawal.date",
			DefaultUserMessage: "The client reactivation date cannot be before the client withdrawal date.",
			Args:               []any{undoWithdrawalDate, client.WithdrawalDate},
		}
	}

	client.ReOpened(currentUserID(user), undoWithdrawalDate)
	if err := s.updateClientRow(ctx, q, client); err != nil {
		return nil, handleClientDataIntegrityIssues(cmd, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	result := &core.CommandProcessingResult{
		ClientID:   core.Int64Ptr(clientID),
		ResourceID: core.Int64Ptr(clientID),
	}
	if !client.ExternalID.IsEmpty() {
		result.ResourceExternalID = client.ExternalID.GetValue()
	}
	return result, nil
}

// AssignStaff mirrors ClientAssignmentWritePlatformService.assignClientStaff.
func (s *ClientService) AssignStaff(ctx context.Context, user *security.AuthenticatedUser, clientID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("ASSIGNSTAFF_CLIENT"); err != nil {
		return nil, err
	}
	if err := s.validator.ValidateAssignStaff(cmd); err != nil {
		return nil, err
	}
	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.store.Query.WithTx(tx)
	client, err := s.findClient(ctx, q, clientID)
	if err != nil {
		return nil, err
	}
	staffID := cmd.ExtractLong(clientapi.StaffIDParamName)
	if staffID != nil {
		if err := validateStaffForOfficeHierarchy(ctx, q, *staffID, client.OfficeHierarchy); err != nil {
			return nil, err
		}
		client.StaffID = staffID
	}
	if err := s.updateClientRow(ctx, q, client); err != nil {
		return nil, handleClientDataIntegrityIssues(cmd, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	changes := map[string]any{clientapi.StaffIDParamName: staffID}
	result := &core.CommandProcessingResult{
		OfficeID:   core.Int64Ptr(client.OfficeID),
		ClientID:   core.Int64Ptr(clientID),
		ResourceID: core.Int64Ptr(clientID),
		Changes:    changes,
	}
	if !client.ExternalID.IsEmpty() {
		result.ResourceExternalID = client.ExternalID.GetValue()
	}
	return result, nil
}

// UnassignStaff mirrors ClientAssignmentWritePlatformService.unassignClientStaff.
func (s *ClientService) UnassignStaff(ctx context.Context, user *security.AuthenticatedUser, clientID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("UNASSIGNSTAFF_CLIENT"); err != nil {
		return nil, err
	}
	if err := s.validator.ValidateUnassignStaff(cmd); err != nil {
		return nil, err
	}
	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.store.Query.WithTx(tx)
	client, err := s.findClient(ctx, q, clientID)
	if err != nil {
		return nil, err
	}
	if client.StaffID == nil {
		return nil, &core.ResourceNotFoundException{
			GlobalisationMessageCode: "error.msg.client.has.no.staff",
			DefaultUserMessage:       "Client with identifier " + strconv.FormatInt(clientID, 10) + " does not have staff",
			Args:                     []any{clientID},
		}
	}
	presentStaffID := *client.StaffID
	if !cmd.IsChangeInLongParameterNamed(clientapi.StaffIDParamName, client.StaffID) {
		client.StaffID = nil
	}
	if err := s.updateClientRow(ctx, q, client); err != nil {
		return nil, handleClientDataIntegrityIssues(cmd, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	changes := map[string]any{clientapi.StaffIDParamName: presentStaffID}
	result := &core.CommandProcessingResult{
		OfficeID:   core.Int64Ptr(client.OfficeID),
		ClientID:   core.Int64Ptr(clientID),
		ResourceID: core.Int64Ptr(clientID),
		Changes:    changes,
	}
	if !client.ExternalID.IsEmpty() {
		result.ResourceExternalID = client.ExternalID.GetValue()
	}
	return result, nil
}
