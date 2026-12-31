package converter

import "time"

// LocalTimeJSONConverter converts LocalTime to/from JSON in ISO_LOCAL_TIME format.
type LocalTimeJSONConverter struct{}

func NewLocalTimeJSONConverter() *LocalTimeJSONConverter {
	return &LocalTimeJSONConverter{}
}

func (c *LocalTimeJSONConverter) ConvertToObject(parser string) (*time.Time, error) {
	if parser == "" {
		return nil, nil
	}
	t, err := time.Parse("15:04:05", parser)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (c *LocalTimeJSONConverter) ConvertToJSON(value *time.Time, generator func(string) error) error {
	if value != nil {
		return generator(value.Format("15:04:05"))
	}
	return nil
}

func (c *LocalTimeJSONConverter) ConvertedType() string {
	return "time.Time"
}

func (c *LocalTimeJSONConverter) IsEmpty(value *time.Time) bool {
	return value == nil
}
