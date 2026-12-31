package coredomain

import "time"

// AbstractAuditableCustom is a custom copy of Spring Data's AbstractAuditable to
// override the column names used on the database. It also uses Instant (here
// time.Time) instead of LocalDateTime for created and modified timestamps.
//
// Make sure to modify the same class in the modules (fineract-investor, etc).
type AbstractAuditableCustom struct {
	AbstractPersistableCustom[int64]
	CreatedBy        *int64     `json:"createdBy,omitempty"`
	CreatedDate      *time.Time `json:"createdDate,omitempty"`
	LastModifiedBy   *int64     `json:"lastModifiedBy,omitempty"`
	LastModifiedDate *time.Time `json:"lastModifiedDate,omitempty"`
}

func (e *AbstractAuditableCustom) GetCreatedBy() *int64 {
	return e.CreatedBy
}

func (e *AbstractAuditableCustom) SetCreatedBy(createdBy *int64) {
	e.CreatedBy = createdBy
}

func (e *AbstractAuditableCustom) GetCreatedDate() *time.Time {
	return e.CreatedDate
}

func (e *AbstractAuditableCustom) SetCreatedDate(createdDate *time.Time) {
	e.CreatedDate = createdDate
}

func (e *AbstractAuditableCustom) GetLastModifiedBy() *int64 {
	return e.LastModifiedBy
}

func (e *AbstractAuditableCustom) SetLastModifiedBy(lastModifiedBy *int64) {
	e.LastModifiedBy = lastModifiedBy
}

func (e *AbstractAuditableCustom) GetLastModifiedDate() *time.Time {
	return e.LastModifiedDate
}

func (e *AbstractAuditableCustom) SetLastModifiedDate(lastModifiedDate *time.Time) {
	e.LastModifiedDate = lastModifiedDate
}
