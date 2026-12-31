// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/ExternalIdFactory.java
package service

import (
	"strings"

	"github.com/google/uuid"

	core "github.com/jbkolaka/fineract-go/fineract-common/core"
)

// ExternalIdFactory mirrors org.apache.fineract.infrastructure.core.service.ExternalIdFactory.
type ExternalIdFactory struct {
	ConfigurationDomainService ConfigurationDomainServicer
}

// ConfigurationDomainServicer is the minimal config contract needed by ExternalIdFactory.
type ConfigurationDomainServicer interface {
	IsExternalIdAutoGenerationEnabled() bool
}

func NewExternalIdFactory(cfg ConfigurationDomainServicer) *ExternalIdFactory {
	return &ExternalIdFactory{ConfigurationDomainService: cfg}
}

// Produce creates an ExternalId from a value, returning empty for blank input.
func ProduceExternalId(value string) core.ExternalId {
	if strings.TrimSpace(value) == "" {
		return core.ExternalId{}
	}
	return core.ExternalId{Value: value}
}

// ProduceExternalIds maps a slice of strings to ExternalIds.
func ProduceExternalIds(values []string) []core.ExternalId {
	result := make([]core.ExternalId, 0, len(values))
	for _, v := range values {
		result = append(result, ProduceExternalId(v))
	}
	return result
}

// Create builds an ExternalId from a string, auto-generating when blank if enabled.
func (f *ExternalIdFactory) Create(externalIdStr string) core.ExternalId {
	if strings.TrimSpace(externalIdStr) == "" {
		if f != nil && f.ConfigurationDomainService != nil && f.ConfigurationDomainService.IsExternalIdAutoGenerationEnabled() {
			return core.ExternalId{Value: uuid.NewString()}
		}
		return core.ExternalId{}
	}
	return core.ExternalId{Value: externalIdStr}
}

// CreateDefault builds an ExternalId from a blank string.
func (f *ExternalIdFactory) CreateDefault() core.ExternalId {
	return f.Create("")
}