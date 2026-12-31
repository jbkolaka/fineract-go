package converter

import "time"

// OffsetTimeJSONConverter converts OffsetTime to/from JSON in ISO_OFFSET_TIME
// format.
type OffsetTimeJSONConverter struct{}

func NewOffsetTimeJSONConverter() *OffsetTimeJSONConverter {
	return &OffsetTimeJSONConverter{}
}

func (c *OffsetTimeJSONConverter) ConvertToObject(parser string) (*time.Time, error) {
	if parser == "" {
		return nil, nil
	}
	t, err := time.Parse("15:04:05Z07:00", parser)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (c *OffsetTimeJSONConverter) ConvertToJSON(value *time.Time, generator func(string) error) error {
	if value != nil {
		return generator(value.Format("15:04:05Z07:00"))
	}
	return nil
}

func (c *OffsetTimeJSONConverter) ConvertedType() string {
	return "time.Time"
}

func (c *OffsetTimeJSONConverter) IsEmpty(value *time.Time) bool {
	return value == nil
}
