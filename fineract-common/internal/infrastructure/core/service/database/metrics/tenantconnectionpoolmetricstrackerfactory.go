package metrics

type MetricsTrackerFactory interface {
	Create(poolName string, poolStats PoolStats) MetricsTracker
}

type TenantConnectionPoolMetricsTrackerFactory struct {
	tenantIdentifier string
	registry         Registerer
}

func NewTenantConnectionPoolMetricsTrackerFactory(
	tenantIdentifier string,
	registry Registerer,
) *TenantConnectionPoolMetricsTrackerFactory {
	return &TenantConnectionPoolMetricsTrackerFactory{
		tenantIdentifier: tenantIdentifier,
		registry:         registry,
	}
}

func (f *TenantConnectionPoolMetricsTrackerFactory) Create(
	poolName string,
	poolStats PoolStats,
) MetricsTracker {
	return NewTenantConnectionPoolMetricsTracker(
		f.tenantIdentifier,
		poolName,
		poolStats,
		f.registry,
	)
}
