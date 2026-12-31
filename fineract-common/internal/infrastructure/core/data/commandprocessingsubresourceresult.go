package data

import coredomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"

// CommandProcessingSubResourceResult is the identifier of a secondary resource
// created as part of a command.
type CommandProcessingSubResourceResult struct {
	ResourceID         *int64                 `json:"resourceId"`
	ResourceExternalID *coredomain.ExternalID `json:"resourceExternalId"`
}

func NewCommandProcessingSubResourceResult(resourceID *int64, resourceExternalID *coredomain.ExternalID) CommandProcessingSubResourceResult {
	// Normalize: nil or empty external id becomes nil
	if resourceExternalID == nil || resourceExternalID.IsEmpty() {
		resourceExternalID = nil
	}
	return CommandProcessingSubResourceResult{
		ResourceID:         resourceID,
		ResourceExternalID: resourceExternalID,
	}
}
