package api

import "time"

// FormatZonedDateTime serializes a zoned date-time as epoch milliseconds.
// This replaces the Gson JsonSerializer adapter; in Go, use a custom
// MarshalJSON on your types or this helper function.
func FormatZonedDateTime(src *time.Time) *int64 {
	if src == nil {
		return nil
	}
	ms := src.UnixMilli()
	return &ms
}
