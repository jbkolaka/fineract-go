package coredomain

// AbstractPersistableCustom is the abstract base class for entities.
//
// Inspired by Spring Data's AbstractPersistable, but the id is always an
// integer (T is typically int64) and auto-generation uses the identity strategy.
// The equals and hashCode methods are deliberately not implemented here
// (untypical for JPA, but "we end up with issues on OpenJPA").
//
// Make sure to modify the same class in the modules (fineract-investor, etc).
type AbstractPersistableCustom[T comparable] struct {
	ID    T    `json:"id"`
	IsNew bool `json:"isNew"`
}

func NewAbstractPersistableCustom[T comparable]() *AbstractPersistableCustom[T] {
	return &AbstractPersistableCustom[T]{IsNew: true}
}

// MarkNotNew marks the entity as not new (called after persist/load).
func (e *AbstractPersistableCustom[T]) MarkNotNew() {
	e.IsNew = false
}

// IsNewEntity returns whether the entity is new.
func (e *AbstractPersistableCustom[T]) IsNewEntity() bool {
	return e.IsNew
}
