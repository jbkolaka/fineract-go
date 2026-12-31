package exception

import (
	"strconv"

	exception "github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/exception"
)

// ExternalAssetOwnerLoanAttributeException is thrown when a loan-level external
// asset owner attribute operation is invalid.
type ExternalAssetOwnerLoanAttributeException struct {
	*exception.AbstractPlatformDomainRuleException
}

func newExternalAssetOwnerLoanAttributeException(errorCode, errorMessage string, loanID int64) *ExternalAssetOwnerLoanAttributeException {
	return &ExternalAssetOwnerLoanAttributeException{
		AbstractPlatformDomainRuleException: exception.NewAbstractPlatformDomainRuleException(
			errorCode, errorMessage, loanID,
		),
	}
}

func NewExternalAssetOwnerLoanAttributeNoLoanLevelCopyException(loanID int64) *ExternalAssetOwnerLoanAttributeException {
	return newExternalAssetOwnerLoanAttributeException(
		"error.msg.externalAssetOwnerLoanAttribute.noLoanLevelCopy",
		"Loan "+strconv.FormatInt(loanID, 10)+" has no loan-level copy of the external asset owner attributes; it follows its loan product.",
		loanID,
	)
}

func NewExternalAssetOwnerLoanAttributeSettlementModelTransferInProgressException(loanID int64) *ExternalAssetOwnerLoanAttributeException {
	return newExternalAssetOwnerLoanAttributeException(
		"error.msg.externalAssetOwnerLoanAttribute.settlementModelTransferInProgress",
		"The settlement model of loan "+strconv.FormatInt(loanID, 10)+" cannot be changed while a transfer of the loan is in progress.",
		loanID,
	)
}
