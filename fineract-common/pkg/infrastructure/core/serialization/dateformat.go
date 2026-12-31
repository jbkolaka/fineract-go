package serialization

import (
	"fmt"
	"time"
)

// DateFormat is a date pattern.
type DateFormat struct {
	Pattern string
}

// Locale is a locale value.
type Locale struct {
	Value string
}

// LocaleFromString creates a Locale from a string.
func LocaleFromString(value string) *Locale {
	return &Locale{Value: value}
}

// ConvertFrom parses a date string using the given format.
func ConvertFrom(dateStr, paramName string, dateFormat DateFormat, locale *Locale) (*time.Time, error) {
	if dateFormat.Pattern == "" {
		return nil, fmt.Errorf("empty date format for parameter %s", paramName)
	}
	t, err := time.Parse(dateFormat.Pattern, dateStr)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
