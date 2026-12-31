// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/api/JsonQuery.java
package api

// JsonQuery is a placeholder for the Java query wrapper.
type JsonQuery struct {
	JSON string
}

// NewJsonQuery creates a new query wrapper.
func NewJsonQuery(json string) *JsonQuery {
	return &JsonQuery{JSON: json}
}