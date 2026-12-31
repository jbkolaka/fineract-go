// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/DateUtils.java
package service

import (
	"time"
)

const (
	DefaultDateFormat     = "2006-01-02"
	DefaultDateTimeFormat = "2006-01-02 15:04:05"
)

// GetSystemZoneId returns the system timezone.
func GetSystemZoneId() *time.Location { return time.Local }

// FormatDate formats a date with the default format.
func FormatDate(t time.Time) string { return t.Format(DefaultDateFormat) }

// ParseLocalDate parses a date string with the default format.
func ParseLocalDate(s string) (time.Time, error) {
	return time.Parse(DefaultDateFormat, s)
}