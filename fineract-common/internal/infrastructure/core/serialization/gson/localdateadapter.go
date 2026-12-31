package gson

import "time"

// LocalDateAdapter is the Gson TypeAdapter for LocalDate in ISO_LOCAL_DATE
// format.
//
// In Java this is a Gson TypeAdapter<LocalDate> — write/read the ISO date
// string. Go has no Gson TypeAdapter — the Go equivalent is a LocalDate wrapper
// type's MarshalJSON/UnmarshalJSON methods (or the earlier
// LocalDateJSONConverter's format/parse logic).
//
// Note: this is the Gson TypeAdapter variant — a different class from the
// earlier `org.apache.fineract.infrastructure.core.api.LocalDateAdapter` (the
// Gson JsonSerializer variant). Both format LocalDate as the ISO date string;
// they differ in the Gson API (TypeAdapter vs JsonSerializer).
type LocalDateAdapter struct{}

func NewLocalDateAdapter() *LocalDateAdapter {
	return &LocalDateAdapter{}
}

// Write serializes the LocalDate to the ISO_LOCAL_DATE string.
func (a *LocalDateAdapter) Write(localDate *time.Time) string {
	if localDate == nil {
		return ""
	}
	return localDate.Format("2006-01-02")
}

// Read parses the ISO_LOCAL_DATE string to a LocalDate.
func (a *LocalDateAdapter) Read(value string) (*time.Time, error) {
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
