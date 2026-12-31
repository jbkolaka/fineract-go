package coredomain

import (
	"github.com/google/uuid"
)

// ExternalID is kept as a compatibility alias for ExternalId.
type ExternalID = ExternalId

// ExternalId is an ExternalId value object.
type ExternalId struct {
	value *string
}

var emptyExternalID = &ExternalId{value: nil}

// NewExternalID creates an ExternalId with the given value. Panics if blank.
func NewExternalID(value string) *ExternalId {
	if isBlank(value) {
		panic("error.external.id.cannot.be.blank")
	}
	v := value
	return &ExternalId{value: &v}
}

// GenerateExternalID creates a new ExternalId with a newly generated UUID.
func GenerateExternalID() *ExternalId {
	return NewExternalID(uuid.NewString())
}

// EmptyExternalID returns the shared empty ExternalId object.
func EmptyExternalID() *ExternalId {
	return emptyExternalID
}

func (e *ExternalId) Value() string {
	if e == nil || e.value == nil {
		return ""
	}
	return *e.value
}

func (e *ExternalId) ValuePtr() *string {
	return e.value
}

func (e *ExternalId) IsEmpty() bool {
	return e == nil || e.value == nil
}

// ThrowExceptionIfEmpty panics if the value is not set.
func (e *ExternalId) ThrowExceptionIfEmpty() {
	if e.IsEmpty() {
		panic("error.external.id.is.not.set: Internal state violation: External id is not set")
	}
}

func (e *ExternalId) Equal(other *ExternalId) bool {
	if e == nil && other == nil {
		return true
	}
	if e == nil || other == nil {
		return false
	}
	if e.value == nil && other.value == nil {
		return true
	}
	if e.value == nil || other.value == nil {
		return false
	}
	return *e.value == *other.value
}

func isBlank(s string) bool {
	for _, r := range s {
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			return false
		}
	}
	return true
}
