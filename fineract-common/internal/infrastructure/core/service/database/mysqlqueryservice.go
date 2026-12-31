package database

// MySQLQueryService is the MySQL implementation of DatabaseQueryService.
type MySQLQueryService struct {
	databaseTypeResolver *DatabaseTypeResolver
}

func NewMySQLQueryService(databaseTypeResolver *DatabaseTypeResolver) *MySQLQueryService {
	return &MySQLQueryService{databaseTypeResolver: databaseTypeResolver}
}

func (s *MySQLQueryService) IsSupported() bool {
	return s.databaseTypeResolver.IsMySQL()
}

func (s *MySQLQueryService) IsTablePresent(dataSource DataSource, tableName string) (bool, error) {
	jdbcTemplate := NewJdbcTemplate(dataSource)
	rowSet, err := jdbcTemplate.QueryForRowSet("SHOW TABLES LIKE ?", tableName)
	if err != nil {
		return false, err
	}
	return rowSet.Next(), nil
}

func (s *MySQLQueryService) GetTableColumns(dataSource DataSource, tableName string) (*SqlRowSet, error) {
	// The Java builds a QueryDSL query against INFORMATION_SCHEMA.COLUMNS with
	// the MySQLTemplates (printSchema). Go has no QueryDSL — the Go equivalent is
	// the raw SQL query (or your query builder):
	//
	//   SELECT COLUMN_NAME, IS_NULLABLE, DATA_TYPE, CHARACTER_MAXIMUM_LENGTH, COLUMN_KEY
	//   FROM INFORMATION_SCHEMA.COLUMNS
	//   WHERE TABLE_SCHEMA = SCHEMA() AND TABLE_NAME = ?
	//   ORDER BY ORDINAL_POSITION ASC
	//
	sql := "SELECT COLUMN_NAME, IS_NULLABLE, DATA_TYPE, CHARACTER_MAXIMUM_LENGTH, COLUMN_KEY " +
		"FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = SCHEMA() AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION ASC"
	jdbcTemplate := NewJdbcTemplate(dataSource)
	columnDefinitions, err := jdbcTemplate.QueryForRowSet(sql, tableName)
	if err != nil {
		return nil, err
	}
	if columnDefinitions.Next() {
		return columnDefinitions, nil
	}
	return nil, NewIllegalArgumentException("Table " + tableName + " is not found")
}

func (s *MySQLQueryService) GetTableIndexes(dataSource DataSource, tableName string) ([]*IndexDetail, error) {
	sql := "SELECT INDEX_NAME FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = SCHEMA() AND TABLE_NAME = ?"
	jdbcTemplate := NewJdbcTemplate(dataSource)
	indexNames, err := jdbcTemplate.QueryForListString(sql, tableName)
	if err != nil {
		return nil, err
	}
	if len(indexNames) == 0 {
		return nil, NewIllegalArgumentException("Table " + tableName + " is not found")
	}
	result := make([]*IndexDetail, 0, len(indexNames))
	for _, indexName := range indexNames {
		result = append(result, NewIndexDetail(indexName))
	}
	return result, nil
}
