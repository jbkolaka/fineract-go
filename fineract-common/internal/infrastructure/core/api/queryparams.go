package api

// QueryParams is the minimal query parameter accessor.
type QueryParams interface {
	First(name string) (string, bool)
}

// Locale is a locale value.
type Locale struct {
	Value string
}

// LocaleFromString creates a Locale from a string.
func LocaleFromString(value string) *Locale {
	return &Locale{Value: value}
}
