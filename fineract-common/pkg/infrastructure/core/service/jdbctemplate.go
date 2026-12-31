package service

// ResultSet is the minimal JDBC result-set contract used by row mappers.
type ResultSet interface {
	GetString(name string) string
}

// JDBCTemplate is the minimal JDBC template.
type JDBCTemplate struct{}

// QueryForListString runs a query and returns the first column as strings.
func (t *JDBCTemplate) QueryForListString(sql string) ([]string, error) {
	return nil, nil
}

// Query runs a query and maps each row with the given mapper.
func (t *JDBCTemplate) Query[T any](sql string, mapper func(ResultSet, int) (T, error)) ([]T, error) {
	return nil, nil
}

// JdbcTemplateFactory creates JDBC templates for a tenant.
type JdbcTemplateFactory interface {
	Create(tenant any) JDBCTemplate
}

// MaskValue masks a secret value.
func MaskValue(value string) string {
	if value == "" {
		return ""
	}
	return "****"
}
