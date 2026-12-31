// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/tenant/JdbcTenantDetailsService.java
package tenant

// JdbcTenantDetailsService is a placeholder for the Java service.
type JdbcTenantDetailsService struct {
	DataSource any
}

// NewJdbcTenantDetailsService creates a new service.
func NewJdbcTenantDetailsService(dataSource any) *JdbcTenantDetailsService {
	return &JdbcTenantDetailsService{DataSource: dataSource}
}