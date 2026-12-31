// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/PagedRequest.java
package service

// PagedRequest mirrors org.apache.fineract.infrastructure.core.service.PagedRequest.
type PagedRequest[T any] struct {
	Request any
	Page    int
	Size    int
	Sorts   []any
}

// NewPagedRequest creates a new PagedRequest.
func NewPagedRequest[T any]() *PagedRequest[T] {
	return &PagedRequest[T]{Size: 10}
}