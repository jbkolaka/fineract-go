package constraints

import (
	"strings"

	"golang.org/x/text/language"
)

type LocaleValidator struct{}

func (LocaleValidator) IsValid(value *string) bool {
	return value != nil && IsValidLocale(*value)
}

func IsValidLocale(value string) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	tag, err := language.Parse(strings.ReplaceAll(value, "_", "-"))
	if err != nil {
		return false
	}
	_, exact := language.CompactIndex(tag)
	return exact
}
