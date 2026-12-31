package exception

import (
	exception "github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/exception"
)

// TransferNotSupportedReason enumerates the reasons a transfer is not supported.
type TransferNotSupportedReason string

const (
	TransferNotSupportedReasonClientDestinationGroupNotSpecified       TransferNotSupportedReason = "CLIENT_DESTINATION_GROUP_NOT_SPECIFIED"
	TransferNotSupportedReasonClientBelongsToMultipleGroups            TransferNotSupportedReason = "CLIENT_BELONGS_TO_MULTIPLE_GROUPS"
	TransferNotSupportedReasonSourceAndDestinationGroupCannotBeSame    TransferNotSupportedReason = "SOURCE_AND_DESTINATION_GROUP_CANNOT_BE_SAME"
	TransferNotSupportedReasonActiveSavingsAccount                     TransferNotSupportedReason = "ACTIVE_SAVINGS_ACCOUNT"
	TransferNotSupportedReasonBulkClientTransferAcrossBranches         TransferNotSupportedReason = "BULK_CLIENT_TRANSFER_ACROSS_BRANCHES"
	TransferNotSupportedReasonDestinationGroupMeetingFrequencyMismatch TransferNotSupportedReason = "DESTINATION_GROUP_MEETING_FREQUENCY_MISMATCH"
	TransferNotSupportedReasonDestinationGroupHasNoMeeting             TransferNotSupportedReason = "DESTINATION_GROUP_HAS_NO_MEETING"
)

// ErrorMessage returns the user-facing message for the reason.
func (r TransferNotSupportedReason) ErrorMessage() string {
	switch r {
	case TransferNotSupportedReasonActiveSavingsAccount:
		return "Cannot transfer Clients/Groups having active Savings accounts"
	case TransferNotSupportedReasonBulkClientTransferAcrossBranches:
		return "Bulk Transfers of clients between Groups in different branches not allowed "
	case TransferNotSupportedReasonClientDestinationGroupNotSpecified:
		return "Destination Group for transfer of clients originally linked to a group not selected "
	case TransferNotSupportedReasonClientBelongsToMultipleGroups:
		return "Transfer of clients linked to multiple groups is not supported  "
	case TransferNotSupportedReasonDestinationGroupMeetingFrequencyMismatch:
		return "Cannot transfer Clients with active accounts between groups with different meeting frequency"
	case TransferNotSupportedReasonSourceAndDestinationGroupCannotBeSame:
		return "Source and destination groups for bulk client transfers should be different"
	case TransferNotSupportedReasonDestinationGroupHasNoMeeting:
		return "Cannot transfer Client with active accounts to a groups with no meeting frequency"
	default:
		return string(r)
	}
}

// ErrorCode returns the error code for the reason.
func (r TransferNotSupportedReason) ErrorCode() string {
	switch r {
	case TransferNotSupportedReasonActiveSavingsAccount:
		return "error.msg.entity.transfers.with.active.savings.accounts"
	case TransferNotSupportedReasonBulkClientTransferAcrossBranches:
		return "error.msg.groups.bulk.client.transfers.to.different.office"
	case TransferNotSupportedReasonClientDestinationGroupNotSpecified:
		return "error.msg.client.transfers.destination.group.absent"
	case TransferNotSupportedReasonClientBelongsToMultipleGroups:
		return "error.msg.client.transfers.with.multiple.group.linkages"
	case TransferNotSupportedReasonDestinationGroupMeetingFrequencyMismatch:
		return "error.msg.client.transfers.with.active.accounts.between.groups.with.different.meeting.frequency"
	case TransferNotSupportedReasonSourceAndDestinationGroupCannotBeSame:
		return "error.msg.groups.bulk.client.transfers.to.same.group"
	case TransferNotSupportedReasonDestinationGroupHasNoMeeting:
		return "error.msg.client.transfers.with.active.accounts.to.group.with.no.meeting.frequencys"
	default:
		return string(r)
	}
}

// TransferNotSupportedException is raised when a transfer is not supported.
type TransferNotSupportedException struct {
	*exception.AbstractPlatformDomainRuleException
}

func NewTransferNotSupportedException(reason TransferNotSupportedReason, defaultUserMessageArgs ...interface{}) *TransferNotSupportedException {
	return &TransferNotSupportedException{
		AbstractPlatformDomainRuleException: exception.NewAbstractPlatformDomainRuleException(
			reason.ErrorCode(),
			reason.ErrorMessage(),
			defaultUserMessageArgs...,
		),
	}
}
