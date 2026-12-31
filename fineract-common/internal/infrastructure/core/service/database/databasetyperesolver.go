package database

// DatabaseTypeResolver resolves the database type from the JDBC driver class name.
type DatabaseTypeResolver struct {
	hikariConfig        *HikariConfig
	currentDatabaseType *DatabaseType
}

var driverMapping = map[string]DatabaseType{
	"org.mariadb.jdbc.Driver":  DatabaseTypeMySQL,
	"com.mysql.jdbc.Driver":    DatabaseTypeMySQL,
	"com.mysql.cj.jdbc.Driver": DatabaseTypeMySQL,
	"org.postgresql.Driver":    DatabaseTypePostgreSQL,
}

func NewDatabaseTypeResolver(hikariConfig *HikariConfig) *DatabaseTypeResolver {
	return &DatabaseTypeResolver{hikariConfig: hikariConfig}
}

// AfterPropertiesSet determines the database type from the HikariConfig's
// driver class name. In Java this is the InitializingBean hook; call it
// explicitly during startup.
func (r *DatabaseTypeResolver) AfterPropertiesSet() error {
	dt, err := determineDatabaseType(r.hikariConfig.DriverClassName())
	if err != nil {
		return err
	}
	r.currentDatabaseType = dt
	return nil
}

func determineDatabaseType(driverClassName string) (*DatabaseType, error) {
	dt, ok := driverMapping[driverClassName]
	if !ok {
		return nil, NewIllegalArgumentException("The driver's class is not supported " + driverClassName)
	}
	return &dt, nil
}

func (r *DatabaseTypeResolver) DatabaseType() *DatabaseType {
	return r.currentDatabaseType
}

func (r *DatabaseTypeResolver) IsPostgreSQL() bool {
	return r.currentDatabaseType != nil && *r.currentDatabaseType == DatabaseTypePostgreSQL
}

func (r *DatabaseTypeResolver) IsMySQL() bool {
	return r.currentDatabaseType != nil && *r.currentDatabaseType == DatabaseTypeMySQL
}
