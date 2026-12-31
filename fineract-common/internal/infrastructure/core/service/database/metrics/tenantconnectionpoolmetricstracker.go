package metrics

import (
	"time"
)

type PoolStats interface {
	GetTotalConnections() int
	GetIdleConnections() int
	GetActiveConnections() int
	GetPendingThreads() int
	GetMaxConnections() int
	GetMinConnections() int
}

type MetricsTracker interface {
	RecordConnectionAcquiredNanos(elapsedAcquiredNanos int64)
	RecordConnectionUsageMillis(elapsedBorrowedMillis int64)
	RecordConnectionTimeout()
	RecordConnectionCreatedMillis(connectionCreatedMillis int64)
	Close()
}

const (
	HikariMetricNamePrefix = "_hikaricp"

	metricCategory               = "pool"
	metricNameWait               = HikariMetricNamePrefix + "_connections_acquire"
	metricNameUsage              = HikariMetricNamePrefix + "_connections_usage"
	metricNameConnect            = HikariMetricNamePrefix + "_connections_creation"
	metricNameTimeoutRate        = HikariMetricNamePrefix + "_connections_timeout"
	metricNameTotalConnections   = HikariMetricNamePrefix + "_connections"
	metricNameIdleConnections    = HikariMetricNamePrefix + "_connections_idle"
	metricNameActiveConnections  = HikariMetricNamePrefix + "_connections_active"
	metricNamePendingConnections = HikariMetricNamePrefix + "_connections_pending"
	metricNameMaxConnections     = HikariMetricNamePrefix + "_connections_max"
	metricNameMinConnections     = HikariMetricNamePrefix + "_connections_min"
)

type TenantConnectionPoolMetricsTracker struct {
	connectionObtainTimer    Histogram
	connectionTimeoutCounter Counter
	connectionUsage          Histogram
	connectionCreation       Histogram
	totalConnectionGauge     GaugeFunc
	idleConnectionGauge      GaugeFunc
	activeConnectionGauge    GaugeFunc
	pendingConnectionGauge   GaugeFunc
	maxConnectionGauge       GaugeFunc
	minConnectionGauge       GaugeFunc
	meterRegistry            Registerer
	poolStats                PoolStats
}

func NewTenantConnectionPoolMetricsTracker(
	tenantIdentifier string,
	poolName string,
	poolStats PoolStats,
	meterRegistry Registerer,
) *TenantConnectionPoolMetricsTracker {
	metricPrefix := "fineract_tenants_" + tenantIdentifier
	constLabels := Labels{metricCategory: poolName}

	tracker := &TenantConnectionPoolMetricsTracker{
		poolStats:     poolStats,
		meterRegistry: meterRegistry,

		connectionObtainTimer: NewHistogram(HistogramOpts{
			Name:        metricPrefix + metricNameWait,
			Help:        "Connection acquire time",
			ConstLabels: constLabels,
		}),

		connectionCreation: NewHistogram(HistogramOpts{
			Name:        metricPrefix + metricNameConnect,
			Help:        "Connection creation time",
			ConstLabels: constLabels,
		}),

		connectionUsage: NewHistogram(HistogramOpts{
			Name:        metricPrefix + metricNameUsage,
			Help:        "Connection usage time",
			ConstLabels: constLabels,
		}),

		connectionTimeoutCounter: NewCounter(CounterOpts{
			Name:        metricPrefix + metricNameTimeoutRate,
			Help:        "Connection timeout total count",
			ConstLabels: constLabels,
		}),

		totalConnectionGauge: NewGaugeFunc(GaugeOpts{
			Name:        metricPrefix + metricNameTotalConnections,
			Help:        "Total connections",
			ConstLabels: constLabels,
		}, func() float64 { return float64(poolStats.GetTotalConnections()) }),

		idleConnectionGauge: NewGaugeFunc(GaugeOpts{
			Name:        metricPrefix + metricNameIdleConnections,
			Help:        "Idle connections",
			ConstLabels: constLabels,
		}, func() float64 { return float64(poolStats.GetIdleConnections()) }),

		activeConnectionGauge: NewGaugeFunc(GaugeOpts{
			Name:        metricPrefix + metricNameActiveConnections,
			Help:        "Active connections",
			ConstLabels: constLabels,
		}, func() float64 { return float64(poolStats.GetActiveConnections()) }),

		pendingConnectionGauge: NewGaugeFunc(GaugeOpts{
			Name:        metricPrefix + metricNamePendingConnections,
			Help:        "Pending threads",
			ConstLabels: constLabels,
		}, func() float64 { return float64(poolStats.GetPendingThreads()) }),

		maxConnectionGauge: NewGaugeFunc(GaugeOpts{
			Name:        metricPrefix + metricNameMaxConnections,
			Help:        "Max connections",
			ConstLabels: constLabels,
		}, func() float64 { return float64(poolStats.GetMaxConnections()) }),

		minConnectionGauge: NewGaugeFunc(GaugeOpts{
			Name:        metricPrefix + metricNameMinConnections,
			Help:        "Min connections",
			ConstLabels: constLabels,
		}, func() float64 { return float64(poolStats.GetMinConnections()) }),
	}

	meterRegistry.MustRegister(
		tracker.connectionObtainTimer,
		tracker.connectionCreation,
		tracker.connectionUsage,
		tracker.connectionTimeoutCounter,
		tracker.totalConnectionGauge,
		tracker.idleConnectionGauge,
		tracker.activeConnectionGauge,
		tracker.pendingConnectionGauge,
		tracker.maxConnectionGauge,
		tracker.minConnectionGauge,
	)

	return tracker
}

func (t *TenantConnectionPoolMetricsTracker) RecordConnectionAcquiredNanos(elapsedAcquiredNanos int64) {
	t.connectionObtainTimer.Observe(float64(elapsedAcquiredNanos) / float64(time.Second))
}

func (t *TenantConnectionPoolMetricsTracker) RecordConnectionUsageMillis(elapsedBorrowedMillis int64) {
	t.connectionUsage.Observe(float64(elapsedBorrowedMillis) / float64(time.Second/time.Millisecond))
}

func (t *TenantConnectionPoolMetricsTracker) RecordConnectionTimeout() {
	t.connectionTimeoutCounter.Inc()
}

func (t *TenantConnectionPoolMetricsTracker) RecordConnectionCreatedMillis(connectionCreatedMillis int64) {
	t.connectionCreation.Observe(float64(connectionCreatedMillis) / float64(time.Second/time.Millisecond))
}

func (t *TenantConnectionPoolMetricsTracker) Close() {
	t.meterRegistry.Unregister(t.connectionObtainTimer)
	t.meterRegistry.Unregister(t.connectionTimeoutCounter)
	t.meterRegistry.Unregister(t.connectionUsage)
	t.meterRegistry.Unregister(t.connectionCreation)
	t.meterRegistry.Unregister(t.totalConnectionGauge)
	t.meterRegistry.Unregister(t.idleConnectionGauge)
	t.meterRegistry.Unregister(t.activeConnectionGauge)
	t.meterRegistry.Unregister(t.pendingConnectionGauge)
	t.meterRegistry.Unregister(t.maxConnectionGauge)
	t.meterRegistry.Unregister(t.minConnectionGauge)
}
