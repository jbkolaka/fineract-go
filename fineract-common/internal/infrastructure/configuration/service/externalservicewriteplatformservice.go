package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/data"
)

// ExternalServiceWritePlatformService writes external service properties.
type ExternalServiceWritePlatformService interface {
	UpdateExternalServicesProperties(externalServiceName string, command *api.JsonCommand) (*data.CommandProcessingResult, error)
}
