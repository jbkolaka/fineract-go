package data

import coredomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"

// CommandProcessingResult represents the successful result of a REST API call
// that results in processing a command.
type CommandProcessingResult struct {
	CommandID              *int64                               `json:"commandId"`
	OfficeID               *int64                               `json:"officeId"`
	GroupID                *int64                               `json:"groupId"`
	ClientID               *int64                               `json:"clientId"`
	LoanID                 *int64                               `json:"loanId"`
	SavingsID              *int64                               `json:"savingsId"`
	ResourceID             *int64                               `json:"resourceId"`
	SubResourceID          *int64                               `json:"subResourceId"`
	TransactionID          *string                              `json:"transactionId"`
	Changes                map[string]interface{}               `json:"changes"`
	CreditBureauReportData map[string]interface{}               `json:"creditBureauReportData"`
	ResourceIdentifier     *string                              `json:"resourceIdentifier"`
	ProductID              *int64                               `json:"productId"`
	GSIMID                 *int64                               `json:"gsimId"`
	GLIMID                 *int64                               `json:"glimId"`
	RollbackTransaction    *bool                                `json:"rollbackTransaction"`
	ResourceExternalID     *coredomain.ExternalID               `json:"resourceExternalId"`
	SubResourceExternalID  *coredomain.ExternalID               `json:"subResourceExternalId"`
	LoanExternalID         *coredomain.ExternalID               `json:"loanExternalId"`
	SubResources           []CommandProcessingSubResourceResult `json:"subResources"`
}

func newCommandProcessingResult(commandID, officeID, groupID, clientID, loanID, savingsID *int64,
	resourceIdentifier *string, resourceID *int64, transactionID *string,
	changes map[string]interface{}, productID, gsimID, glimID *int64,
	creditBureauReportData map[string]interface{}, rollbackTransaction *bool, subResourceID *int64,
	resourceExternalID, subResourceExternalID, loanExternalID *coredomain.ExternalID,
	subResources []CommandProcessingSubResourceResult) *CommandProcessingResult {
	result := &CommandProcessingResult{
		CommandID:              commandID,
		OfficeID:               officeID,
		GroupID:                groupID,
		ClientID:               clientID,
		LoanID:                 loanID,
		SavingsID:              savingsID,
		ResourceIdentifier:     resourceIdentifier,
		ResourceID:             resourceID,
		Changes:                changes,
		TransactionID:          transactionID,
		ProductID:              productID,
		GSIMID:                 gsimID,
		GLIMID:                 glimID,
		CreditBureauReportData: creditBureauReportData,
		RollbackTransaction:    rollbackTransaction,
		ResourceExternalID:     setExternalIDOrNil(resourceExternalID),
		LoanExternalID:         setExternalIDOrNil(loanExternalID),
		SubResources:           subResources,
	}
	if len(subResources) == 0 {
		result.SubResources = nil
	}
	if len(result.SubResources) > 0 {
		first := result.SubResources[0]
		result.SubResourceID = first.ResourceID
		result.SubResourceExternalID = setExternalIDOrNil(first.ResourceExternalID)
	} else {
		result.SubResourceID = subResourceID
		result.SubResourceExternalID = setExternalIDOrNil(subResourceExternalID)
	}
	return result
}

func (r *CommandProcessingResult) ChangesMap() map[string]interface{} {
	if len(r.Changes) > 0 {
		return r.Changes
	}
	return nil
}

func (r *CommandProcessingResult) HasChanges() bool {
	return len(r.Changes) > 0
}

func (r *CommandProcessingResult) IsRollbackTransaction() bool {
	return r.RollbackTransaction != nil && *r.RollbackTransaction
}

func setExternalIDOrNil(externalID *coredomain.ExternalID) *coredomain.ExternalID {
	if externalID == nil || externalID.IsEmpty() {
		return nil
	}
	return externalID
}

// CommandProcessingResultFromCommandProcessingResult copies the result with a
// new resource id.
func CommandProcessingResultFromCommandProcessingResult(commandResult *CommandProcessingResult, resourceID *int64) *CommandProcessingResult {
	return newCommandProcessingResult(
		commandResult.CommandID, commandResult.OfficeID, commandResult.GroupID, commandResult.ClientID,
		commandResult.LoanID, commandResult.SavingsID, commandResult.ResourceIdentifier, resourceID,
		commandResult.TransactionID, commandResult.Changes, commandResult.ProductID, commandResult.GSIMID,
		commandResult.GLIMID, commandResult.CreditBureauReportData, commandResult.RollbackTransaction,
		commandResult.SubResourceID, commandResult.ResourceExternalID, commandResult.SubResourceExternalID,
		commandResult.LoanExternalID, commandResult.SubResources)
}

// CommandProcessingResultFromDetails creates a CommandProcessingResult from
// the given details.
func CommandProcessingResultFromDetails(commandID, officeID, groupID, clientID, loanID, savingsID *int64,
	resourceIdentifier *string, entityID, gsimID, glimID *int64, creditBureauReportData map[string]interface{},
	transactionID *string, changes map[string]interface{}, productID *int64, rollbackTransaction *bool,
	subResourceID *int64, resourceExternalID, subResourceExternalID, loanExternalID *coredomain.ExternalID,
	subResources []CommandProcessingSubResourceResult) *CommandProcessingResult {
	return newCommandProcessingResult(commandID, officeID, groupID, clientID, loanID, savingsID, resourceIdentifier,
		entityID, transactionID, changes, productID, gsimID, glimID, creditBureauReportData, rollbackTransaction,
		subResourceID, resourceExternalID, subResourceExternalID, loanExternalID, subResources)
}

func CommandProcessingResultCommandOnlyResult(commandID *int64) *CommandProcessingResult {
	return newCommandProcessingResult(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil)
}

func CommandProcessingResultResourceResult(resourceID, commandID *int64, changes map[string]interface{}) *CommandProcessingResult {
	return newCommandProcessingResult(nil, nil, nil, nil, nil, nil, nil, resourceID, nil, changes, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil)
}

func CommandProcessingResultResourceResultSimple(resourceID, commandID *int64) *CommandProcessingResult {
	return CommandProcessingResultResourceResult(resourceID, commandID, nil)
}

func CommandProcessingResultWithChanges(resourceID *int64, changes map[string]interface{}) *CommandProcessingResult {
	return newCommandProcessingResult(nil, nil, nil, nil, nil, nil, nil, resourceID, nil, changes, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil)
}

func CommandProcessingResultEmpty() *CommandProcessingResult {
	return newCommandProcessingResult(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil)
}
