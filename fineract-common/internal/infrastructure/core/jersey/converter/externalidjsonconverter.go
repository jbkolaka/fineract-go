package converter

import coredomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"

// ExternalIdJSONConverter converts ExternalId to/from JSON.
type ExternalIdJSONConverter struct{}

func NewExternalIdJSONConverter() *ExternalIdJSONConverter {
	return &ExternalIdJSONConverter{}
}

func (c *ExternalIdJSONConverter) ConvertToObject(parser string) (*coredomain.ExternalId, error) {
	// Java: result = ExternalId.empty(); if (parser.hasToken(VALUE_STRING)) { result = new ExternalId(parser.getText()); } return result
	if parser == "" {
		return coredomain.EmptyExternalID(), nil
	}
	return coredomain.NewExternalID(parser), nil
}

func (c *ExternalIdJSONConverter) ConvertToJSON(value *coredomain.ExternalId, generator func(string) error) error {
	if value != nil && !value.IsEmpty() {
		return generator(value.Value())
	}
	// Java: else { generator.writeNull(); } — the Go caller writes JSON null
	return nil
}

func (c *ExternalIdJSONConverter) ConvertedType() string {
	return "ExternalId"
}

func (c *ExternalIdJSONConverter) IsEmpty(value *coredomain.ExternalId) bool {
	return value == nil || value.IsEmpty()
}
