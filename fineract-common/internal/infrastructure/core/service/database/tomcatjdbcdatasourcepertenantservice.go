package database

import (
	"log"
	"sync"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// TomcatJdbcDataSourcePerTenantService returns a new or existing connection pool
// data source based on the tenant details in the request context.
type TomcatJdbcDataSourcePerTenantService struct {
	tenantDataSource                  DataSource
	tenantDetailsService              *TenantDetailsService
	dataSourcePerTenantServiceFactory *DataSourcePerTenantServiceFactory
	tenantMoneyInitializingSet        sync.Map                          // map[int64]struct{}
	moneyHelperInitializationService  *MoneyHelperInitializationService // optional
}

var tenantToDataSourceMap sync.Map // map[int64]DataSource

func NewTomcatJdbcDataSourcePerTenantService(
	tenantDataSource DataSource,
	tenantDetailsService *TenantDetailsService,
	dataSourcePerTenantServiceFactory *DataSourcePerTenantServiceFactory,
	moneyHelperInitializationService *MoneyHelperInitializationService,
) *TomcatJdbcDataSourcePerTenantService {
	return &TomcatJdbcDataSourcePerTenantService{
		tenantDataSource:                  tenantDataSource,
		tenantDetailsService:              tenantDetailsService,
		dataSourcePerTenantServiceFactory: dataSourcePerTenantServiceFactory,
		moneyHelperInitializationService:  moneyHelperInitializationService,
	}
}

func (s *TomcatJdbcDataSourcePerTenantService) RetrieveDataSource() DataSource {
	// default to tenant database datasource
	actualDataSource := s.tenantDataSource

	tenant := service.GetTenant()
	if tenant != nil {
		tenantConnection, _ := tenant.Connection.(*FineractPlatformTenantConnection)
		tenantConnectionKey := tenantConnection.ConnectionID
		// if tenantConnection information is available, switch to the appropriate
		// datasource for that tenant.
		if dataSource, ok := tenantToDataSourceMap.Load(tenantConnectionKey); ok {
			actualDataSource = dataSource.(DataSource)
		} else {
			dataSource, _ := s.dataSourcePerTenantServiceFactory.CreateNewDataSourceFor(tenant, tenantConnection)
			tenantToDataSourceMap.Store(tenantConnectionKey, dataSource)
			actualDataSource = dataSource
		}
	}

	// TODO: This is definitely not the optimal place to initialize the rounding
	// modes. Preferably nothing should use a statically referenced context and
	// the initialization should happen within the rounding mode retrieval.
	if s.moneyHelperInitializationService != nil && tenant != nil {
		tc, _ := tenant.Connection.(*FineractPlatformTenantConnection)
		connectionID := *tc.ConnectionID
		if _, initializing := s.tenantMoneyInitializingSet.Load(connectionID); !initializing &&
			!s.moneyHelperInitializationService.IsTenantInitialized(tenant) {
			// Double check to prevent visibility and race-condition issues
			s.tenantMoneyInitializingSet.Store(connectionID, struct{}{})
			s.moneyHelperInitializationService.InitializeTenantRoundingMode(tenant)
			s.tenantMoneyInitializingSet.Delete(connectionID)
		}
	}

	return actualDataSource
}

// OnApplicationEvent initializes the data source connection for all tenants on
// the application context refresh. In Java this is the Spring event listener;
// in Go, call it explicitly during startup.
func (s *TomcatJdbcDataSourcePerTenantService) OnApplicationEvent() {
	allTenants := s.tenantDetailsService.FindAllTenants()
	for _, tenant := range allTenants {
		s.initializeDataSourceConnection(tenant)
	}
}

func (s *TomcatJdbcDataSourcePerTenantService) initializeDataSourceConnection(tenant *FineractPlatformTenant) {
	log.Printf("debug: Initializing database connection for %s", tenant.Name)
	tenantConnection := tenant.Connection
	tenantConnectionKey := tenantConnection.ConnectionID
	if _, ok := tenantToDataSourceMap.Load(tenantConnectionKey); ok {
		log.Printf("debug: Database connection for %s initialized", tenant.Name)
		return
	}
	serviceTenant := &service.Tenant{Identifier: tenant.TenantIdentifier, Name: tenant.Name, Connection: tenant.Connection}
	tenantSpecificDataSource, err := s.dataSourcePerTenantServiceFactory.CreateNewDataSourceFor(serviceTenant, tenantConnection)
	if err != nil {
		log.Printf("error: Error while initializing database connection for %s: %v", tenant.Name, err)
		return
	}
	tenantToDataSourceMap.Store(tenantConnectionKey, tenantSpecificDataSource)
	if connection, err := tenantSpecificDataSource.GetConnection(); err == nil {
		url := connection.GetMetaData().GetURL()
		log.Printf("debug: Established database connection with URL %s", url)
		connection.Close()
	} else {
		log.Printf("error: Error while initializing database connection for %s: %v", tenant.Name, err)
	}
	log.Printf("debug: Database connection for %s initialized", tenant.Name)
}
