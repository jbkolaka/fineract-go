package mapper

import (
	codedata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/data"
	codedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/codes/domain"
)

// CodeValueMapper maps CodeValue entities to CodeValueData DTOs.
//
// In Java this is a MapStruct @Mapper interface; MapStruct generates the
// implementation at compile time. Go has no annotation processor, so this
// becomes a plain mapper struct with explicit Map methods.
type CodeValueMapper struct{}

func NewCodeValueMapper() *CodeValueMapper {
	return &CodeValueMapper{}
}

// Map maps a CodeValue to a CodeValueData, with the source "label" mapped to
// the target "name" field.
func (m *CodeValueMapper) Map(source *codedomain.CodeValue) *codedata.CodeValueData {
	if source == nil {
		return nil
	}
	id := source.ID
	position := source.Position
	return &codedata.CodeValueData{
		ID:          &id,
		Name:        derefString(source.Label),
		Position:    &position,
		Description: source.Description,
		Active:      &source.IsActive,
		Mandatory:   &source.Mandatory,
	}
}

// MapList maps a slice of CodeValue entities to CodeValueData DTOs.
func (m *CodeValueMapper) MapList(source []*codedomain.CodeValue) []*codedata.CodeValueData {
	result := make([]*codedata.CodeValueData, 0, len(source))
	for _, s := range source {
		result = append(result, m.Map(s))
	}
	return result
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
