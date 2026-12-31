package database

// DatabaseQueryService provides dialect-specific database queries.
type DatabaseQueryService interface {
	IsSupported() bool
	IsTablePresent(dataSource DataSource, tableName string) (bool, error)
	// TODO: This needs to be improved to have a custom POJO return type instead
	// of the raw SqlRowSet
	GetTableColumns(dataSource DataSource, tableName string) (*SqlRowSet, error)
	GetTableIndexes(dataSource DataSource, tableName string) ([]*IndexDetail, error)
}
