package database

// PostgreSQLQueryService is the PostgreSQL implementation of DatabaseQueryService.
type PostgreSQLQueryService struct {
	databaseTypeResolver *DatabaseTypeResolver
}

func NewPostgreSQLQueryService(databaseTypeResolver *DatabaseTypeResolver) *PostgreSQLQueryService {
	return &PostgreSQLQueryService{databaseTypeResolver: databaseTypeResolver}
}

func (s *PostgreSQLQueryService) IsSupported() bool {
	return s.databaseTypeResolver.IsPostgreSQL()
}

func (s *PostgreSQLQueryService) IsTablePresent(dataSource DataSource, tableName string) (bool, error) {
	jdbcTemplate := NewJdbcTemplate(dataSource)
	result, err := jdbcTemplate.QueryForObjectInt(
		"SELECT COUNT(table_name) FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = ?",
		tableName)
	if err != nil {
		return false, err
	}
	return result == 1, nil
}

func (s *PostgreSQLQueryService) GetTableColumns(dataSource DataSource, tableName string) (*SqlRowSet, error) {
	// The Java builds a QueryDSL query against information_schema.columns with
	// the coalesce(max_length) projection and the ordinal_position=1 column_key
	// expression. Go's equivalent raw SQL:
	//
	//   SELECT column_name, is_nullable, data_type,
	//          COALESCE(character_maximum_length, numeric_precision, datetime_precision) AS max_length,
	//          (ordinal_position = 1) AS column_key
	//   FROM information_schema.columns
	//   WHERE table_catalog = current_catalog AND table_schema = current_schema() AND table_name = ?
	//   ORDER BY ordinal_position ASC
	//
	sql := "SELECT column_name, is_nullable, data_type, " +
		"COALESCE(character_maximum_length, numeric_precision, datetime_precision) AS max_length, " +
		"(ordinal_position = 1) AS column_key " +
		"FROM information_schema.columns " +
		"WHERE table_catalog = current_catalog AND table_schema = current_schema() AND table_name = ? " +
		"ORDER BY ordinal_position ASC"
	columnDefinitions, err := NewJdbcTemplate(dataSource).QueryForRowSet(sql, tableName)
	if err != nil {
		return nil, err
	}
	if columnDefinitions.Next() {
		return columnDefinitions, nil
	}
	return nil, NewIllegalArgumentException("Table " + tableName + " is not found")
}

func (s *PostgreSQLQueryService) GetTableIndexes(dataSource DataSource, tableName string) ([]*IndexDetail, error) {
	sql := "SELECT indexname FROM pg_indexes WHERE schemaname = current_schema() AND tablename = ?"
	indexNames, err := NewJdbcTemplate(dataSource).QueryForListString(sql, tableName)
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
