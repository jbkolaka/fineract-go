package api

import "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/domain"

type BusinessDateUpdateResponse struct {
	Description string                                `json:"description"`
	Type        domain.BusinessDateType               `json:"type"`
	Date        LocalDate                             `json:"date"`
	Changes     map[domain.BusinessDateType]LocalDate `json:"changes,omitempty"`
}
