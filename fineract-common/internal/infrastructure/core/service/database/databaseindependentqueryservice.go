package database

// DatabaseIndependentQueryService delegates to the database-specific query
// service (chosen via the supported service list).
type DatabaseIndependentQueryService struct {
	queryServices []DatabaseQueryService
}

func NewDatabaseIndependentQueryService(queryServices []DatabaseQueryService) *DatabaseIndependentQueryService {
	return &DatabaseIndependentQueryService{queryServices: queryServices}
}

func (s *DatabaseIndependentQueryService) choose(dataSource DataSource) (DatabaseQueryService, error) {
	if len(s.queryServices) > 0 {
		for _, qs := range s.queryServices {
			if qs.IsSupported() {
				return qs, nil
			}
		}
	}
	// Need the connection's metadata URL for the error message (the Java does
	// dataSource.getConnection().getMetaData().getURL()).
	url := ""
	if conn, err := dataSource.GetConnection(); err == nil {
		url = conn.GetMetaData().GetURL()
	}
	return nil, NewIllegalStateException("DataSource not supported: " + url)
}

func (s *DatabaseIndependentQueryService) IsSupported() bool {
	return true
}

func (s *DatabaseIndependentQueryService) IsTablePresent(dataSource DataSource, tableName string) (bool, error) {
	qs, err := s.choose(dataSource)
	if err != nil {
		return false, err
	}
	return qs.IsTablePresent(dataSource, tableName)
}

func (s *DatabaseIndependentQueryService) GetTableColumns(dataSource DataSource, tableName string) (*SqlRowSet, error) {
	qs, err := s.choose(dataSource)
	if err != nil {
		return nil, err
	}
	return qs.GetTableColumns(dataSource, tableName)
}

func (s *DatabaseIndependentQueryService) GetTableIndexes(dataSource DataSource, tableName string) ([]*IndexDetail, error) {
	qs, err := s.choose(dataSource)
	if err != nil {
		return nil, err
	}
	return qs.GetTableIndexes(dataSource, tableName)
}
