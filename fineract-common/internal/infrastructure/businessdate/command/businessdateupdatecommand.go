package command

import "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/data/api"

type BusinessDateUpdateCommand struct {
	Payload *api.BusinessDateUpdateRequest
}

func (BusinessDateUpdateCommand) EntityName() string { return "BUSINESS_DATE" }
func (BusinessDateUpdateCommand) ActionName() string { return "UPDATE" }
