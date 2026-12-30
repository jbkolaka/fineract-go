package domain

import (
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// ExternalIDConverter converts an ExternalID to/from a database string column.
type ExternalIDConverter struct{}

func (c *ExternalIDConverter) ConvertToDatabaseColumn(externalID *domain.ExternalID) *string {
	if externalID != nil {
		return externalID.Value()
	}
	return nil
}

func (c *ExternalIDConverter) ConvertToEntityAttribute(externalID *string) *domain.ExternalID {
	if externalID == nil || strings.TrimSpace(*externalID) == "" {
		return domain.EmptyExternalID()
	}
	return service.Produce(externalID)
}
