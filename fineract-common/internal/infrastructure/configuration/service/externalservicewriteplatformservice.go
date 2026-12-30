package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// ExternalServiceWritePlatformService writes external service properties.
type ExternalServiceWritePlatformService interface {
	UpdateExternalServicesProperties(externalServiceName string, command *api.JsonCommand) (*data.CommandProcessingResult, error)
}
