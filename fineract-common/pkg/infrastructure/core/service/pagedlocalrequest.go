// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/PagedLocalRequest.java
package service

// PagedLocalRequest mirrors org.apache.fineract.infrastructure.core.service.PagedLocalRequest.
type PagedLocalRequest[T any] struct {
	PagedRequest[T]
	DateFormat     string
	DateTimeFormat string
	Locale         string
}