package coredomain

import "time"

// AbstractAuditableWithUTCDateTimeCustom is a custom copy of Spring Data's
// AbstractAuditable to override the column names used on the database. It uses
// OffsetDateTime for created and modified timestamps, converted from tenant TZ
// to UTC before storing and back after fetching.
//
// Make sure to modify the same class in the modules (fineract-investor, etc).
type AbstractAuditableWithUTCDateTimeCustom[T comparable] struct {
	AbstractPersistableCustom[T]
	CreatedBy        *int64     `json:"createdBy,omitempty"`
	CreatedDate      *time.Time `json:"createdDate,omitempty"`
	LastModifiedBy   *int64     `json:"lastModifiedBy,omitempty"`
	LastModifiedDate *time.Time `json:"lastModifiedDate,omitempty"`
}

func NewAbstractAuditableWithUTCDateTimeCustom[T comparable]() *AbstractAuditableWithUTCDateTimeCustom[T] {
	return &AbstractAuditableWithUTCDateTimeCustom[T]{
		AbstractPersistableCustom: *NewAbstractPersistableCustom[T](),
	}
}

func (e *AbstractAuditableWithUTCDateTimeCustom[T]) GetCreatedBy() *int64 {
	return e.CreatedBy
}

func (e *AbstractAuditableWithUTCDateTimeCustom[T]) GetCreatedDate() *time.Time {
	return e.CreatedDate
}

func (e *AbstractAuditableWithUTCDateTimeCustom[T]) GetLastModifiedBy() *int64 {
	return e.LastModifiedBy
}

func (e *AbstractAuditableWithUTCDateTimeCustom[T]) GetLastModifiedDate() *time.Time {
	return e.LastModifiedDate
}
