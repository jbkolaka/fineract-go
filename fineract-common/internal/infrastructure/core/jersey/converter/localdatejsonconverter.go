package converter

import "time"

// LocalDateJSONConverter converts LocalDate to/from JSON in ISO_LOCAL_DATE
// format.
//
// Note: in Java this is registered in the JacksonLocalDateBeanSerializerModifier
// (the LocalDate property-vs-collection format distinction) — see the earlier
// Jackson3WebFormatModule conversion.
type LocalDateJSONConverter struct{}

func NewLocalDateJSONConverter() *LocalDateJSONConverter {
	return &LocalDateJSONConverter{}
}

func (c *LocalDateJSONConverter) ConvertToObject(parser string) (*time.Time, error) {
	if parser == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", parser)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (c *LocalDateJSONConverter) ConvertToJSON(value *time.Time, generator func(string) error) error {
	if value != nil {
		return generator(value.Format("2006-01-02"))
	}
	return nil
}

func (c *LocalDateJSONConverter) ConvertedType() string {
	return "time.Time"
}

func (c *LocalDateJSONConverter) IsEmpty(value *time.Time) bool {
	return value == nil
}
