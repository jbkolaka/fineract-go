package api

import "time"

// FormatOffsetTime serializes an offset time in ISO-8601 offset time format.
func FormatOffsetTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	formatted := t.Format(time.RFC3339)
	return &formatted
}
