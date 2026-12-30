package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// CodeWritePlatformService writes codes.
type CodeWritePlatformService interface {
	CreateCode(command *api.JsonCommand) (*data.CommandProcessingResult, error)
	UpdateCode(codeID int64, command *api.JsonCommand) (*data.CommandProcessingResult, error)
	DeleteCode(codeID int64) (*data.CommandProcessingResult, error)
}
