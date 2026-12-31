package converter

import (
	"strings"
	"time"
)

// DateJSONConverter converts java.util.Date to/from JSON in ISO-8601 instant
// format.
type DateJSONConverter struct{}

func NewDateJSONConverter() *DateJSONConverter {
	return &DateJSONConverter{}
}

func (c *DateJSONConverter) ConvertToObject(parser string) (*time.Time, error) {
	// Java: if (parser.hasToken(VALUE_STRING)) { Date.from(Instant.from(FORMATTER.parse(parser.getText()))) } else null
	if parser == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339Nano, parser)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (c *DateJSONConverter) ConvertToJSON(value *time.Time, generator func(string) error) error {
	if value != nil {
		return generator(value.UTC().Format(time.RFC3339Nano))
	}
	return nil
}

func (c *DateJSONConverter) ConvertedType() string {
	return "time.Time"
}

func (c *DateJSONConverter) IsEmpty(value *time.Time) bool {
	return value == nil
}

// stripQuotes is a helper for the parser-string assumption (the Java JsonParser
// reads the token; the Go conversion takes the raw string value).
func stripQuotes(s string) string {
	return strings.Trim(s, "\"")
}
