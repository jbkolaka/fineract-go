package converter

import "time"

// LocalDateTimeJSONConverter converts LocalDateTime to/from JSON in
// ISO_LOCAL_DATE_TIME format.
type LocalDateTimeJSONConverter struct{}

func NewLocalDateTimeJSONConverter() *LocalDateTimeJSONConverter {
	return &LocalDateTimeJSONConverter{}
}

func (c *LocalDateTimeJSONConverter) ConvertToObject(parser string) (*time.Time, error) {
	if parser == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02T15:04:05", parser)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (c *LocalDateTimeJSONConverter) ConvertToJSON(value *time.Time, generator func(string) error) error {
	if value != nil {
		return generator(value.Format("2006-01-02T15:04:05"))
	}
	return nil
}

func (c *LocalDateTimeJSONConverter) ConvertedType() string {
	return "time.Time"
}

func (c *LocalDateTimeJSONConverter) IsEmpty(value *time.Time) bool {
	return value == nil
}
