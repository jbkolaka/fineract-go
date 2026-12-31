// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/Page.java
package service

// Page holds a page of items with a total filtered count.
type Page[E any] struct {
	TotalFilteredRecords int
	PageItems            []E
}

// NewPage creates a new Page.
func NewPage[E any](pageItems []E, totalFilteredRecords int) *Page[E] {
	return &Page[E]{PageItems: pageItems, TotalFilteredRecords: totalFilteredRecords}
}