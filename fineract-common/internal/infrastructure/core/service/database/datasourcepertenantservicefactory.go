package database

import (
	"log"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// DataSourcePerTenantServiceFactory creates the per-tenant data source based on
// the FineractPlatformTenantConnection details.
type DataSourcePerTenantServiceFactory struct {
	hikariConfig              *HikariConfig
	fineractProperties        *FineractProperties
	tenantDataSource          DataSource
	hikariDataSourceFactory   *HikariDataSourceFactory
	databasePasswordEncryptor *DatabasePasswordEncryptor
	meterRegistry             *MeterRegistry // optional
}

func NewDataSourcePerTenantServiceFactory(
	hikariConfig *HikariConfig,
	fineractProperties *FineractProperties,
	tenantDataSource DataSource,
	hikariDataSourceFactory *HikariDataSourceFactory,
	databasePasswordEncryptor *DatabasePasswordEncryptor,
	meterRegistry *MeterRegistry,
) *DataSourcePerTenantServiceFactory {
	return &DataSourcePerTenantServiceFactory{
		hikariConfig:              hikariConfig,
		fineractProperties:        fineractProperties,
		tenantDataSource:          tenantDataSource,
		hikariDataSourceFactory:   hikariDataSourceFactory,
		databasePasswordEncryptor: databasePasswordEncryptor,
		meterRegistry:             meterRegistry,
	}
}

// CreateNewDataSourceFor creates a new data source for the given tenant and
// connection.
func (f *DataSourcePerTenantServiceFactory) CreateNewDataSourceFor(tenant *service.Tenant, tenantConnection *FineractPlatformTenantConnection) (DataSource, error) {
	if !f.databasePasswordEncryptor.IsMasterPasswordHashValid(tenantConnection.MasterPasswordHash) {
		return nil, NewIllegalArgumentException(
			"Invalid master password on tenant connection " + itoa64(*tenantConnection.ConnectionID) + ".")
	}
	protocol := ResolveProtocol(f.hikariConfig.DriverClassName())

	// Default properties for writing
	schemaServer := tenantConnection.SchemaServer
	schemaPort := tenantConnection.SchemaServerPort
	schemaName := tenantConnection.SchemaName
	schemaUsername := tenantConnection.SchemaUsername
	schemaPassword := tenantConnection.SchemaPassword
	schemaConnectionParameters := tenantConnection.SchemaConnectionParameters
	// Properties for read-only mode
	if f.fineractProperties.Mode.IsReadOnlyMode() {
		schemaServer = defaultIfBlank(tenantConnection.ReadOnlySchemaServer, schemaServer)
		schemaPort = defaultIfBlank(tenantConnection.ReadOnlySchemaServerPort, schemaPort)
		schemaName = defaultIfBlank(tenantConnection.ReadOnlySchemaName, schemaName)
		schemaUsername = defaultIfBlank(tenantConnection.ReadOnlySchemaUsername, schemaUsername)
		schemaPassword = defaultIfBlank(tenantConnection.ReadOnlySchemaPassword, schemaPassword)
		schemaConnectionParameters = defaultIfBlank(tenantConnection.ReadOnlySchemaConnectionParameters, schemaConnectionParameters)
	}
	jdbcURL := ToJdbcURL(protocol, schemaServer, schemaPort, schemaName, schemaConnectionParameters)
	log.Printf("debug: %s", jdbcURL)

	config := NewHikariConfig()
	config.SetReadOnly(f.fineractProperties.Mode.IsReadOnlyMode())
	config.SetJdbcURL(jdbcURL)
	config.SetPoolName(schemaName + "_pool")
	config.SetUsername(schemaUsername)
	decryptedPassword, err := f.databasePasswordEncryptor.Decrypt(schemaPassword)
	if err != nil {
		return nil, err
	}
	config.SetPassword(decryptedPassword)
	config.SetMinimumIdle(f.getMinPoolSize(tenantConnection))
	config.SetMaximumPoolSize(f.getMaxPoolSize(tenantConnection))
	config.SetValidationTimeout(tenantConnection.ValidationInterval)
	config.SetDriverClassName(f.hikariConfig.DriverClassName())
	config.SetConnectionTestQuery(f.hikariConfig.ConnectionTestQuery())
	config.SetAutoCommit(f.hikariConfig.IsAutoCommit())
	config.SetTransactionIsolation(f.hikariConfig.TransactionIsolation())
	config.SetLeakDetectionThreshold(f.getLeakDetectionThreshold())
	// Taken from the tenant store pool so that connections are recycled (e.g.
	// after a database failover) and kept alive within the limits of load
	// balancers and managed databases, not only after HikariCP's defaults
	config.SetMaxLifetime(f.hikariConfig.MaxLifetime())
	config.SetKeepaliveTime(f.hikariConfig.KeepaliveTime())

	// MBean monitoring
	config.SetRegisterMbeans(true)
	if f.meterRegistry != nil {
		config.SetMetricsTrackerFactory(NewTenantConnectionPoolMetricsTrackerFactory(tenant.Identifier, f.meterRegistry))
	}

	config.SetDataSourceProperties(f.hikariConfig.DataSourceProperties())

	if config.GetLeakDetectionThreshold() > 0 {
		log.Printf("warn: Tenant datasource %s leak detection enabled at %dms; Hikari will log borrower stack traces for long-held connections",
			config.GetPoolName(), config.GetLeakDetectionThreshold())
	}

	return f.hikariDataSourceFactory.Create(config), nil
}

func (f *DataSourcePerTenantServiceFactory) getMaxPoolSize(tenantConnection *FineractPlatformTenantConnection) int {
	configOverride := &FineractTenantConnectionConfig{}
	if configOverride.IsMaxPoolSizeSet() {
		maxPoolSize := configOverride.MaxPoolSize()
		log.Printf("info: Overriding tenant datasource maximum pool size configuration to %d", maxPoolSize)
		return maxPoolSize
	}
	return tenantConnection.MaxActive
}

func (f *DataSourcePerTenantServiceFactory) getMinPoolSize(tenantConnection *FineractPlatformTenantConnection) int {
	configOverride := &FineractTenantConnectionConfig{}
	if configOverride.IsMinPoolSizeSet() {
		minPoolSize := configOverride.MinPoolSize()
		log.Printf("info: Overriding tenant datasource minimum pool size configuration to %d", minPoolSize)
		return minPoolSize
	}
	return tenantConnection.InitialSize
}

func (f *DataSourcePerTenantServiceFactory) getLeakDetectionThreshold() int64 {
	configOverride := &FineractTenantConnectionConfig{}
	if configOverride.IsLeakDetectionThresholdSet() {
		return configOverride.LeakDetectionThreshold()
	}
	return f.hikariConfig.LeakDetectionThreshold()
}
