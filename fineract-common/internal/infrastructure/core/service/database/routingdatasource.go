package database

import (
	"log"
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// RoutingDataSource routes to another data source depending on the tenant
// details in the request context.
type RoutingDataSource struct {
	dataSourceServiceFactory                *RoutingDataSourceServiceFactory
	connectionCheckoutDiagnosticsEnabled    bool
	connectionCheckoutDiagnosticsStackDepth int
}

func NewRoutingDataSource(
	dataSourceServiceFactory *RoutingDataSourceServiceFactory,
	connectionCheckoutDiagnosticsEnabled bool,
	connectionCheckoutDiagnosticsStackDepth int,
) *RoutingDataSource {
	return &RoutingDataSource{
		dataSourceServiceFactory:                dataSourceServiceFactory,
		connectionCheckoutDiagnosticsEnabled:    connectionCheckoutDiagnosticsEnabled,
		connectionCheckoutDiagnosticsStackDepth: connectionCheckoutDiagnosticsStackDepth,
	}
}

func (d *RoutingDataSource) GetConnection() (Connection, error) {
	targetDataSource, err := d.DetermineTargetDataSource()
	if err != nil {
		return nil, err
	}
	connection, err := targetDataSource.GetConnection()
	if err != nil {
		d.logConnectionCheckoutFailure(targetDataSource, "", err)
		return nil, err
	}
	d.logConnectionCheckout(targetDataSource, "")
	return connection, nil
}

func (d *RoutingDataSource) GetConnectionWithCredentials(username, password string) (Connection, error) {
	targetDataSource, err := d.DetermineTargetDataSource()
	if err != nil {
		return nil, err
	}
	connection, err := targetDataSource.GetConnectionWithCredentials(username, password)
	if err != nil {
		d.logConnectionCheckoutFailure(targetDataSource, username, err)
		return nil, err
	}
	d.logConnectionCheckout(targetDataSource, username)
	return connection, nil
}

func (d *RoutingDataSource) DetermineTargetDataSource() (DataSource, error) {
	service, err := d.dataSourceServiceFactory.DetermineDataSourceService()
	if err != nil {
		return nil, err
	}
	return service.RetrieveDataSource(), nil
}

func (d *RoutingDataSource) logConnectionCheckout(targetDataSource DataSource, username string) {
	if !d.connectionCheckoutDiagnosticsEnabled {
		return
	}
	log.Printf("debug: Tenant datasource connection checkout: tenant=%s, username=%s, transaction=%s, hikari=%s, stack=%s",
		d.tenant(), defaultStr(username), d.transactionState(), d.hikariState(targetDataSource), d.compactStack())
}

func (d *RoutingDataSource) logConnectionCheckoutFailure(targetDataSource DataSource, username string, exception error) {
	if !d.connectionCheckoutDiagnosticsEnabled {
		return
	}
	log.Printf("warn: Tenant datasource connection checkout failed: tenant=%s, username=%s, transaction=%s, hikari=%s, error=%s, stack=%s",
		d.tenant(), defaultStr(username), d.transactionState(), d.hikariState(targetDataSource), exception.Error(), d.compactStack())
}

func (d *RoutingDataSource) tenant() string {
	tenant := service.GetTenant()
	if tenant == nil {
		return "<none>"
	}
	if conn, ok := tenant.Connection.(*FineractPlatformTenantConnection); ok && conn != nil && conn.ConnectionID != nil {
		return tenant.TenantIdentifier + "/connection:" + itoa64(*conn.ConnectionID)
	}
	return tenant.TenantIdentifier
}

func (d *RoutingDataSource) transactionState() string {
	return "actualActive=" + boolStr(transactionSynchronizationManagerIsActualTransactionActive()) +
		", synchronizationActive=" + boolStr(transactionSynchronizationManagerIsSynchronizationActive()) +
		", readOnly=" + boolStr(transactionSynchronizationManagerIsCurrentTransactionReadOnly()) +
		", name=" + transactionSynchronizationManagerGetCurrentTransactionName()
}

func (d *RoutingDataSource) hikariState(targetDataSource DataSource) string {
	hikariDataSource, ok := targetDataSource.(*HikariDataSource)
	if !ok {
		return typeName(targetDataSource)
	}
	poolMXBean := hikariDataSource.HikariPoolMXBean()
	if poolMXBean == nil {
		return "poolName=" + hikariDataSource.PoolName() + ", mxBean=<unavailable>"
	}
	return "poolName=" + hikariDataSource.PoolName() +
		", total=" + itoa(poolMXBean.TotalConnections()) +
		", active=" + itoa(poolMXBean.ActiveConnections()) +
		", idle=" + itoa(poolMXBean.IdleConnections()) +
		", waiting=" + itoa(poolMXBean.ThreadsAwaitingConnection())
}

func (d *RoutingDataSource) compactStack() string {
	stackTrace := threadGetStackTrace()
	var builder strings.Builder
	added := 0
	for _, element := range stackTrace {
		className := element.ClassName()
		if className == "java.lang.Thread" || className == "org.apache.fineract.infrastructure.core.service.database.RoutingDataSource" {
			continue
		}
		if added > 0 {
			builder.WriteString(" <- ")
		}
		builder.WriteString(className)
		builder.WriteString(".")
		builder.WriteString(element.MethodName())
		builder.WriteString(":")
		builder.WriteString(itoa(element.LineNumber()))
		added++
		if added >= d.connectionCheckoutDiagnosticsStackDepth {
			break
		}
	}
	return builder.String()
}
