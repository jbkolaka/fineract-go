// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/tenant/TenantMapper.java
package tenant

// TenantMapper is a placeholder for the Java row mapper.
type TenantMapper struct {
	IsReport bool
}

// NewTenantMapper creates a new mapper.
func NewTenantMapper(isReport bool) *TenantMapper {
	return &TenantMapper{IsReport: isReport}
}

// Schema returns the SQL fragment for tenant selection.
func (m *TenantMapper) Schema() string {
	if m.IsReport {
		return " on t.report_Id = ts.id"
	}
	return " on t.oltp_Id = ts.id"
}