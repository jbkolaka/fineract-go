package core

import (
	"fmt"
	"strings"
	"time"
)

// SupportedDateLayouts maps Fineract/Java DateTimeFormatter patterns to Go time layouts.
var SupportedDateLayouts = map[string]string{
	"dd MMMM yyyy": "02 January 2006",
	"dd MMM yyyy":  "02 Jan 2006",
	"dd-MM-yyyy":   "02-01-2006",
	"dd/MM/yyyy":   "02/01/2006",
	"yyyy-MM-dd":   "2006-01-02",
	"yyyy/MM/dd":   "2006/01/02",
	"MM/dd/yyyy":   "01/02/2006",
	"d MMMM yyyy":  "2 January 2006",
	"d MMM yyyy":   "2 Jan 2006",
}

// IsValidDateFormat checks whether a Fineract dateFormat pattern is supported.
func IsValidDateFormat(dateFormat string) bool {
	if _, ok := SupportedDateLayouts[strings.TrimSpace(dateFormat)]; ok {
		return true
	}
	return false
}

// IsValidLocale checks basic BCP-47/Java locale syntax (e.g., "en", "en_US", "en-GB").
func IsValidLocale(locale string) bool {
	s := strings.TrimSpace(locale)
	if s == "" {
		return false
	}
	s = strings.ReplaceAll(s, "-", "_")
	parts := strings.Split(s, "_")
	if len(parts) > 3 {
		return false
	}
	lang := parts[0]
	if len(lang) != 2 && len(lang) != 3 {
		return false
	}
	for _, r := range lang {
		if r < 'a' || r > 'z' {
			return false
		}
	}
	return true
}

// ParseLocalDate parses a date string using a Fineract dateFormat (defaults to yyyy-MM-dd).
func ParseLocalDate(value, dateFormat string) (time.Time, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return time.Time{}, fmt.Errorf("date value is blank")
	}
	df := strings.TrimSpace(dateFormat)
	if df == "" {
		df = "yyyy-MM-dd"
	}
	layout, ok := SupportedDateLayouts[df]
	if !ok {
		return time.Time{}, fmt.Errorf("unsupported dateFormat: %q", dateFormat)
	}
	t, err := time.Parse(layout, v)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q for format %q: %w", value, df, err)
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), nil
}

// FormatLocalDate formats a date in ISO yyyy-MM-dd format.
func FormatLocalDate(t time.Time) string {
	return t.UTC().Format("2006-01-02")
}

// DateToArray converts a time.Time to Fineract's JSON [year, month, day] array.
func DateToArray(t time.Time) [3]int {
	u := t.UTC()
	return [3]int{u.Year(), int(u.Month()), u.Day()}
}

// ArrayToDate converts a Fineract [year, month, day] JSON array to UTC midnight time.Time.
func ArrayToDate(parts []int) (time.Time, error) {
	if len(parts) != 3 {
		return time.Time{}, fmt.Errorf("date array must have 3 elements, got %d", len(parts))
	}
	t := time.Date(parts[0], time.Month(parts[1]), parts[2], 0, 0, 0, 0, time.UTC)
	if t.Year() != parts[0] || int(t.Month()) != parts[1] || t.Day() != parts[2] {
		return time.Time{}, fmt.Errorf("invalid calendar date: %v", parts)
	}
	return t, nil
}
