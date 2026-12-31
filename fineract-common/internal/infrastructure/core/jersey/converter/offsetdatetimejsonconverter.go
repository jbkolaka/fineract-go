package converter

import "time"

// OffsetDateTimeJSONConverter converts OffsetDateTime to/from JSON in
// ISO_OFFSET_DATE_TIME format.
type OffsetDateTimeJSONConverter struct{}

func NewOffsetDateTimeJSONConverter() *OffsetDateTimeJSONConverter {
	return &OffsetDateTimeJSONConverter{}
}

func (c *OffsetDateTimeJSONConverter) ConvertToObject(parser string) (*time.Time, error) {
	if parser == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, parser)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (c *OffsetDateTimeJSONConverter) ConvertToJSON(value *time.Time, generator func(string) error) error {
	if value != nil {
		return generator(value.Format(time.RFC3339))
	}
	return nil
}

func (c *OffsetDateTimeJSONConverter) ConvertedType() string {
	return "time.Time"
}

func (c *OffsetDateTimeJSONConverter) IsEmpty(value *time.Time) bool {
	return value == nil
}
