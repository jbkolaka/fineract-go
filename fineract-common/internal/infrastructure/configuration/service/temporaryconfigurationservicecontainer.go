package service

import (
	"sync"

	configurationdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/domain"
)

var (
	staticRefConfigurationServiceMu sync.RWMutex
	staticRefConfigurationService   configurationdomain.ConfigurationDomainService
)

// TemporaryConfigurationServiceContainer provides temporary (static) access to
// the configuration service.
//
// TODO: To be deleted when the code cleanup / refactor finished (of Loan.java)
// and we don't need this workaround anymore.
type TemporaryConfigurationServiceContainer struct {
	configurationDomainService configurationdomain.ConfigurationDomainService
}

func NewTemporaryConfigurationServiceContainer(
	configurationDomainService configurationdomain.ConfigurationDomainService,
) *TemporaryConfigurationServiceContainer {
	return &TemporaryConfigurationServiceContainer{configurationDomainService: configurationDomainService}
}

// IsExternalIDAutoGenerationEnabled provides static access to the config
// service. To avoid any abuse of this temporary solution, only the
// isExternalIdAutoGenerationEnabled() is exposed.
func IsExternalIDAutoGenerationEnabled() bool {
	staticRefConfigurationServiceMu.RLock()
	svc := staticRefConfigurationService
	staticRefConfigurationServiceMu.RUnlock()
	return svc.IsExternalIDAutoGenerationEnabled()
}

// AfterPropertiesSet stores the injected config service in the static
// reference. In Java this is annotated with @Override / InitializingBean; in Go
// call it explicitly during application startup.
func (c *TemporaryConfigurationServiceContainer) AfterPropertiesSet() error {
	staticRefConfigurationServiceMu.Lock()
	staticRefConfigurationService = c.configurationDomainService
	staticRefConfigurationServiceMu.Unlock()
	return nil
}
