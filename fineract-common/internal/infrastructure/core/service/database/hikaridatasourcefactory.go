package database

// HikariDataSourceFactory creates HikariDataSource instances.
//
// In Java this is a thin @Component wrapper around HikariDataSource. Go has no
// HikariCP — the Go equivalent is the database/sql pool (sql.Open + the
// driver's pool configuration, or a pool library). This is the structural
// counterpart.
type HikariDataSourceFactory struct{}

func NewHikariDataSourceFactory() *HikariDataSourceFactory {
	return &HikariDataSourceFactory{}
}

// Create creates the data source from the given config.
func (f *HikariDataSourceFactory) Create(config *HikariConfig) *HikariDataSource {
	return NewHikariDataSource(config)
}
