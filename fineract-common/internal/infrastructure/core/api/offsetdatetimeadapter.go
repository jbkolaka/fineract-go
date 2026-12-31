package api

import "time"

// FormatOffsetDateTime serializes an offset date-time in ISO-8601 offset
// date-time format.
func FormatOffsetDateTime(dateTime *time.Time) *string {
	if dateTime == nil {
		return nil
	}
	formatted := dateTime.Format(time.RFC3339)
	return &formatted
}
