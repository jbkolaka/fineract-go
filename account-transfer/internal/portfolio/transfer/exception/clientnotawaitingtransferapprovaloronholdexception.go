package exception

import (
	"fmt"

	exception "github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/exception"
)

// ClientNotAwaitingTransferApprovalOrOnHoldException is raised when a client
// is neither awaiting a transfer nor on hold.
type ClientNotAwaitingTransferApprovalOrOnHoldException struct {
	*exception.AbstractPlatformDomainRuleException
}

func NewClientNotAwaitingTransferApprovalOrOnHoldException(clientID int64) *ClientNotAwaitingTransferApprovalOrOnHoldException {
	msg := fmt.Sprintf("The Client with id `%d` is neither awaiting a transfer nor on hold", clientID)
	return &ClientNotAwaitingTransferApprovalOrOnHoldException{
		AbstractPlatformDomainRuleException: exception.NewAbstractPlatformDomainRuleException(
			"error.msg.client.not.awaiting.transfer.approval.or.on.hold.exception",
			msg,
			clientID,
		),
	}
}
