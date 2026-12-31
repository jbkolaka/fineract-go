package database

import "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"

// RoutingDataSourceServiceFactory determines the data source service based on
// the ThreadLocal context for this request.
type RoutingDataSourceServiceFactory struct {
	applicationContext ApplicationContext
}

func NewRoutingDataSourceServiceFactory(applicationContext ApplicationContext) *RoutingDataSourceServiceFactory {
	return &RoutingDataSourceServiceFactory{applicationContext: applicationContext}
}

func (f *RoutingDataSourceServiceFactory) DetermineDataSourceService() (RoutingDataSourceService, error) {
	serviceName := "tomcatJdbcDataSourcePerTenantService"
	if service.CONTEXT_TENANTS == service.GetDataSourceContext() {
		serviceName = "dataSourceForTenants"
	}
	return f.applicationContext.GetBean(serviceName).(RoutingDataSourceService), nil
}
