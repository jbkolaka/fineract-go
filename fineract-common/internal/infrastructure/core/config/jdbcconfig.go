package config

// JdbcConfig configures JDBC, QueryDSL and Spring Data JDBC.
//
// In Java this is a @Profile("!liquibase-only") @Configuration with
// @EnableJdbcRepositories. Go has no profile or annotation-driven repository
// scanning — wire the JDBC components when not in liquibase-only mode.
type JdbcConfig struct{}

func NewJdbcConfig() *JdbcConfig {
	return &JdbcConfig{}
}

// JdbcDialect returns the JDBC dialect. Spring Data JDBC 4 resolves the dialect
// eagerly by probing the DataSource, which does not work with the per-tenant
// RoutingDataSource; MariaDB is handled as MySQL throughout Fineract.
func (c *JdbcConfig) JdbcDialect(databaseTypeResolver *DatabaseTypeResolver) JdbcDialect {
	if databaseTypeResolver.IsPostgreSQL() {
		return JdbcPostgresDialectInstance
	}
	return JdbcMySQLDialectInstance
}

func (c *JdbcConfig) JdbcTemplate(dataSource *RoutingDataSource) *JdbcTemplate {
	return NewJdbcTemplate(dataSource)
}

func (c *JdbcConfig) NamedParameterJdbcTemplate(dataSource *RoutingDataSource) *NamedParameterJdbcTemplate {
	return NewNamedParameterJdbcTemplate(dataSource)
}

func (c *JdbcConfig) QuerydslConfiguration(databaseTypeResolver *DatabaseTypeResolver) *querydslConfiguration {
	var templates interface{}
	if databaseTypeResolver.IsPostgreSQL() {
		templates = PostgreSQLTemplatesBuilder().Build()
	} else {
		templates = MySQLTemplatesBuilder().Build()
	}
	config := NewQuerydslConfiguration(templates)
	config.SetExceptionTranslator(NewSpringExceptionTranslator())
	return config
}

func (c *JdbcConfig) SQLQueryFactory(config *querydslConfiguration, dataSource *DataSource) *SQLQueryFactory {
	return NewSQLQueryFactory(config, NewSpringConnectionProvider(dataSource))
}
