// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/PaginationHelper.java
package service

// PaginationHelper is a placeholder for the Java pagination helper.
type PaginationHelper struct {
	SQLGenerator      any
	DatabaseTypeResolver any
}

// NewPaginationHelper creates a new helper.
func NewPaginationHelper(sqlGenerator, databaseTypeResolver any) *PaginationHelper {
	return &PaginationHelper{SQLGenerator: sqlGenerator, DatabaseTypeResolver: databaseTypeResolver}
}