package domain

import (
	codedata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/data"
)

// CodeValue is the persistent entity for a code value.
type CodeValue struct {
	// ID and audit fields inherited from AbstractPersistableCustom<Long>
	ID          int64
	Label       *string
	Position    int
	Description *string
	Code        *Code
	IsActive    bool
	Mandatory   bool
}

func NewCodeValue() *CodeValue {
	return &CodeValue{}
}

func CodeValueCreateNew(code *Code, label string, position int, description *string, isActive, mandatory bool) *CodeValue {
	cv := NewCodeValue()
	cv.SetCode(code)
	cv.SetLabel(defaultIfEmpty(&label, nil))
	cv.SetPosition(position)
	cv.SetDescription(description)
	cv.SetActive(isActive)
	cv.SetMandatory(mandatory)
	return cv
}

func (cv *CodeValue) SetCode(code *Code) *CodeValue {
	cv.Code = code
	return cv
}

func (cv *CodeValue) SetLabel(label *string) *CodeValue {
	cv.Label = label
	return cv
}

func (cv *CodeValue) SetPosition(position int) *CodeValue {
	cv.Position = position
	return cv
}

func (cv *CodeValue) SetDescription(description *string) *CodeValue {
	cv.Description = description
	return cv
}

func (cv *CodeValue) SetActive(active bool) *CodeValue {
	cv.IsActive = active
	return cv
}

func (cv *CodeValue) SetMandatory(mandatory bool) *CodeValue {
	cv.Mandatory = mandatory
	return cv
}

func (cv *CodeValue) UpdateLabel(label *string) {
	cv.Label = defaultIfEmpty(label, nil)
}

func (cv *CodeValue) UpdateDescription(description *string) {
	cv.Description = defaultIfEmpty(description, nil)
}

func (cv *CodeValue) UpdatePosition(position int) {
	cv.Position = position
}

func (cv *CodeValue) UpdateActive(active bool) {
	cv.IsActive = active
}

func (cv *CodeValue) ToData() *codedata.CodeValueData {
	id := cv.ID
	position := cv.Position
	return codedata.CodeValueDataInstance(&id, derefString(cv.Label), cv.Description, &position, cv.IsActive, cv.Mandatory)
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
