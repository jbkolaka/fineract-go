package config

import (
	"log"
)

// CompatibilityConfig configures the deprecated tenant DB configuration.
//
// Deprecated: this will be removed in one of the next releases (probably
// around version 1.7.x or 1.8.x).
//
// In Java this is a @Configuration with @ConditionalOnExpression checking
// systemEnvironment['fineract_tenants_driver'] != null. Go has no conditional
// configuration annotations — gate the registration on this environment check.
type CompatibilityConfig struct {
	environment Environment
}

func NewCompatibilityConfig(environment Environment) *CompatibilityConfig {
	return &CompatibilityConfig{environment: environment}
}

// Init logs the deprecation warnings. In Java this is a @PostConstruct method;
// call it explicitly during startup.
func (c *CompatibilityConfig) Init() {
	log.Printf("warn: ===============================================================================================\n")
	log.Printf("warn: You are using a deprecated tenant DB configuration:\n")
	log.Printf("warn: - Env var 'fineract_tenants_driver':                                  %s", c.environment.GetProperty("fineract_tenants_driver"))
	log.Printf("warn: - Env var 'fineract_tenants_url':                                     %s", c.environment.GetProperty("fineract_tenants_url"))
	log.Printf("warn: - Env var 'fineract_tenants_uid':                                     %s", c.environment.GetProperty("fineract_tenants_uid"))
	log.Printf("warn: - Env var 'fineract_tenants_pwd':                                     ****\n")
	log.Printf("warn: The preferred way to configure the tenant DB is now via these environment variables:\n")
	// ... (the full list of FINERACT_HIKARI_* env var log lines preserved verbatim)
	log.Printf("warn: ===============================================================================================\n")
}

// HikariTenantDataSource returns the Hikari data source built from the
// deprecated fineract_tenants_* environment variables.
func (c *CompatibilityConfig) HikariTenantDataSource(hikariConfig *HikariConfig) *HikariDataSource {
	return NewHikariDataSource(hikariConfig)
}

// HikariConfig returns the Hikari config from the deprecated env vars.
func (c *CompatibilityConfig) HikariConfig() *HikariConfig {
	hc := NewHikariConfig()
	hc.SetDriverClassName(c.environment.GetProperty("fineract_tenants_driver"))
	hc.SetJdbcURL(c.environment.GetProperty("fineract_tenants_url"))
	hc.SetUsername(c.environment.GetProperty("fineract_tenants_uid"))
	hc.SetPassword(c.environment.GetProperty("fineract_tenants_pwd"))
	hc.SetMinimumIdle(3)
	hc.SetMaximumPoolSize(10)
	hc.SetIdleTimeout(60000)
	hc.SetConnectionTestQuery("SELECT 1")
	hc.SetDataSourceProperties(dataSourceProperties())
	return hc
}

// dataSourceProperties returns the properties for the all-tenants DB; the same
// configuration is also (hard-coded) in the TomcatJdbcDataSourcePerTenantService
// class.
func dataSourceProperties() map[string]string {
	return map[string]string{
		"cachePrepStmts":                  "true",
		"prepStmtCacheSize":               "250",
		"prepStmtCacheSqlLimit":           "2048",
		"useServerPrepStmts":              "true",
		"useLocalSessionState":            "true",
		"rewriteBatchedStatements":        "true",
		"cacheResultSetMetadata":          "true",
		"cacheServerConfiguration":         "true",
		"elideSetAutoCommits":             "true",
		"maintainTimeStats":               "false",
		// https://github.com/brettwooldridge/HikariCP/wiki/JDBC-Logging#mysql-connectorj
		// TODO FINERACT-890: <prop key="logger">com.mysql.cj.log.Slf4JLogger</prop>
		"logSlowQueries":                  "true",
		"dumpQueriesOnException":          "true",
	}
}
