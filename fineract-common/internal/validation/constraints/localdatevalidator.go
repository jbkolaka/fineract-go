package constraints

import (
	"fmt"
	"reflect"
	"strings"
	"time"
)

type LocalDateValidator struct {
	constraint LocalDate
}

func NewLocalDateValidator(constraint LocalDate) LocalDateValidator {
	return LocalDateValidator{constraint: constraint}
}

func (v LocalDateValidator) Validate(value any) (bool, error) {
	if value == nil {
		return false, nil
	}
	date, err := stringField(value, v.constraint.DateField)
	if err != nil {
		return false, err
	}
	format, err := stringField(value, v.constraint.FormatField)
	if err != nil {
		return false, err
	}
	locale, err := stringField(value, v.constraint.LocaleField)
	if err != nil {
		return false, err
	}
	if strings.TrimSpace(date) == "" || strings.TrimSpace(format) == "" || strings.TrimSpace(locale) == "" {
		return false, nil
	}
	_, err = ParseLocalDate(date, format, locale)
	return err == nil, nil
}

func ParseLocalDate(date, pattern, locale string) (time.Time, error) {
	if !IsValidLocale(locale) {
		return time.Time{}, fmt.Errorf("invalid locale %q", locale)
	}
	tokens, err := tokenizeDatePattern(pattern)
	if err != nil {
		return time.Time{}, err
	}
	layout, err := goDateLayout(tokens)
	if err != nil {
		return time.Time{}, err
	}
	candidates := []string{layout, layout + " 15:04:05"}
	var lastErr error
	for _, candidate := range candidates {
		parsed, parseErr := time.ParseInLocation(candidate, date, time.UTC)
		if parseErr == nil {
			return parsed, nil
		}
		lastErr = parseErr
	}
	return time.Time{}, lastErr
}

func goDateLayout(tokens []datePatternToken) (string, error) {
	var layout strings.Builder
	for _, token := range tokens {
		if token.symbol == 0 {
			layout.WriteString(token.literal)
			continue
		}
		var part string
		switch token.symbol {
		case 'y', 'u':
			if token.count == 2 {
				part = "06"
			} else {
				part = "2006"
			}
		case 'M', 'L':
			switch token.count {
			case 1:
				part = "1"
			case 2:
				part = "01"
			case 3:
				part = "Jan"
			case 4:
				part = "January"
			case 5:
				part = "J"
			}
		case 'd':
			if token.count == 1 {
				part = "2"
			} else {
				part = "02"
			}
		case 'D':
			part = "002"
		case 'E', 'e', 'c':
			if token.count < 4 {
				part = "Mon"
			} else {
				part = "Monday"
			}
		case 'H':
			part = "15"
		case 'm':
			part = "04"
		case 's':
			part = "05"
		case 'a':
			part = "PM"
		default:
			return "", fmt.Errorf("date pattern letter %c is not supported for date parsing", token.symbol)
		}
		layout.WriteString(part)
	}
	return layout.String(), nil
}

func stringField(value any, name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("local-date field name is empty")
	}
	reflected := reflect.ValueOf(value)
	for reflected.Kind() == reflect.Pointer || reflected.Kind() == reflect.Interface {
		if reflected.IsNil() {
			return "", nil
		}
		reflected = reflected.Elem()
	}
	if reflected.Kind() != reflect.Struct {
		return "", fmt.Errorf("local-date validation expects a struct, got %s", reflected.Kind())
	}
	field := reflected.FieldByName(name)
	if !field.IsValid() {
		for i := 0; i < reflected.NumField(); i++ {
			structField := reflected.Type().Field(i)
			if strings.Split(structField.Tag.Get("json"), ",")[0] == name {
				field = reflected.Field(i)
				break
			}
		}
	}
	if !field.IsValid() || !field.CanInterface() {
		return "", fmt.Errorf("local-date field %q is not accessible", name)
	}
	if field.Kind() == reflect.Pointer {
		if field.IsNil() {
			return "", nil
		}
		field = field.Elem()
	}
	if field.Kind() != reflect.String {
		return "", fmt.Errorf("local-date field %q must be a string", name)
	}
	return field.String(), nil
}
