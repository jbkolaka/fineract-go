package api

import "time"

// FormatDate serializes a time.Time in ISO-8601 instant format (used for
// java.util.Date). This replaces the Gson JsonSerializer adapter; in Go, use a
// custom MarshalJSON on your types or this helper function.
func FormatDate(src *time.Time) *string {
	if src == nil {
		return nil
	}
	formatted := src.UTC().Format(time.RFC3339Nano)
	return &formatted
}
