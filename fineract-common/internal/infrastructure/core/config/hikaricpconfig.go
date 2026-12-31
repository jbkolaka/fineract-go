package config

// HikariCpConfig configures the Hikari data source.
//
// In Java this is a @Configuration with @ConditionalOnExpression checking
// systemEnvironment['fineract_tenants_driver'] == null. Go has no conditional
// configuration annotations — gate the registration on this environment check.
//
// TODO: we can get rid of this config class by defining
// "spring.hikariTenantDataSource.hikari.*" in "application.properties" and
// enabling auto-configuration
type HikariCpConfig struct{}

func NewHikariCpConfig() *HikariCpConfig {
	return &HikariCpConfig{}
}

// HikariTenantDataSource returns the Hikari data source (configured via the
// spring.datasource.hikari prefix).
func (c *HikariCpConfig) HikariTenantDataSource() *HikariDataSource {
	return NewHikariDataSourceEmpty()
}
