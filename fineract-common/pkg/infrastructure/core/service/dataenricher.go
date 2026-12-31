// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/DataEnricher.java
package service

// DataEnricher enriches data of type T.
type DataEnricher[T any] interface {
	GetDataType() any
	IsDataTypeSupported(dataType any) bool
	Enrich(data T)
	EnrichData(data any)
}