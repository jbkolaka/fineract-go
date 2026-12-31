package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/pkg/infrastructure/core/data"
)

// GlobalConfigurationWritePlatformService writes global configuration.
type GlobalConfigurationWritePlatformService interface {
	Update(configID int64, command *api.JsonCommand) (*data.CommandProcessingResult, error)
	AddSurveyConfig(name string) error
}
