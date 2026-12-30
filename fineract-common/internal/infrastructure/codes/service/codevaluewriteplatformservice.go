package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// CodeValueWritePlatformService writes code values.
type CodeValueWritePlatformService interface {
	CreateCodeValue(command *api.JsonCommand) (*data.CommandProcessingResult, error)
	UpdateCodeValue(codeValueID int64, command *api.JsonCommand) (*data.CommandProcessingResult, error)
	DeleteCodeValue(codeID, codeValueID int64) (*data.CommandProcessingResult, error)
}
