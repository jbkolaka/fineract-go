package database

// RoutingDataSourceService provides the appropriate data source for the tenant
// of the current request.
type RoutingDataSourceService interface {
	RetrieveDataSource() DataSource
}
