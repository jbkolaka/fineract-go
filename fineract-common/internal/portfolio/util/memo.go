// Source: fineract-progressive-loan/src/main/java/org/apache/fineract/portfolio/util/Memo.java
package util

// Memo is an object value cache for calculations.
type Memo[T any] struct {
	value       T
	dependencies []any
	useReferenceCheck bool
}

// NewMemo creates a new Memo with the given supplier.
func NewMemo[T any](supplier func() T) *Memo[T] {
	return &Memo[T]{value: supplier()}
}

// Get returns the cached value.
func (m *Memo[T]) Get() T {
	return m.value
}