package serialization

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// JSONParserHelper is the helper class to extract values of JSON-named
// attributes.
//
// In Java this uses Gson's JsonElement (a JSON tree) and extracts values by
// parameter name (with the date/time/locale handling, the integer/bigdecimal
// parsing, the locale validation, the date/time parsing with the dateFormat and
// locale parameters). Go has no Gson — the Go equivalent parses the JSON into a
// map[string]interface{} (or json.RawMessage) and extracts the values, with the
// locale/date-format parsing reimplemented against time.Parse / strconv /
// shopspring/decimal.
//
// The extraction methods below take the JSON element placeholder (the map or
// tree node) and the parameter name, returning the typed value or nil.
type JSONParserHelper struct{}

func NewJSONParserHelper() *JSONParserHelper {
	return &JSONParserHelper{}
}

func (h *JSONParserHelper) ParameterExists(parameterName string, element interface{}) bool {
	if element == nil {
		return false
	}
	obj, ok := element.(map[string]interface{})
	if !ok {
		return false
	}
	_, exists := obj[parameterName]
	return exists
}

// ParameterHasValue checks whether the parameter has a non-blank value.
func (h *JSONParserHelper) ParameterHasValue(parameterName string, element interface{}) bool {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return false
	}
	valueObject, exists := obj[parameterName]
	if !exists || valueObject == nil {
		return false
	}
	switch v := valueObject.(type) {
	case []interface{}:
		return len(v) > 0
	case map[string]interface{}:
		return len(v) > 0
	case string:
		return strings.TrimSpace(v) != ""
	default:
		return true
	}
}

func (h *JSONParserHelper) ExtractBooleanNamed(parameterName string, element interface{}, requestParametersDetected map[string]struct{}) *bool {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	value, exists := obj[parameterName]
	if !exists {
		return nil
	}
	requestParametersDetected[parameterName] = struct{}{}
	if b, ok := value.(bool); ok {
		return &b
	}
	if s, ok := value.(string); ok {
		b := strings.EqualFold(strings.TrimSpace(s), "true")
		return &b
	}
	return nil
}

func (h *JSONParserHelper) ExtractLongNamed(parameterName string, element interface{}, parametersPassedInRequest map[string]struct{}) *int64 {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	value, exists := obj[parameterName]
	if !exists {
		return nil
	}
	parametersPassedInRequest[parameterName] = struct{}{}
	stringValue := toStringValue(value)
	if strings.TrimSpace(stringValue) == "" {
		return nil
	}
	v, err := strconv.ParseInt(stringValue, 10, 64)
	if err != nil {
		return nil
	}
	return &v
}

func (h *JSONParserHelper) ExtractStringNamed(parameterName string, element interface{}, parametersPassedInRequest map[string]struct{}) *string {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	value, exists := obj[parameterName]
	if !exists {
		return nil
	}
	parametersPassedInRequest[parameterName] = struct{}{}
	valueAsString := toStringValue(value)
	if strings.TrimSpace(valueAsString) == "" {
		return nil
	}
	return &valueAsString
}

func (h *JSONParserHelper) ExtractBigDecimalWithLocaleNamed(parameterName string, element interface{}, modifiedParameters map[string]struct{}) *decimal.Decimal {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	locale := h.ExtractLocaleValue(obj)
	return h.ExtractBigDecimalNamed(parameterName, obj, locale, modifiedParameters)
}

func (h *JSONParserHelper) ExtractBigDecimalNamed(parameterName string, element map[string]interface{}, locale string, modifiedParameters map[string]struct{}) *decimal.Decimal {
	value, exists := element[parameterName]
	if !exists {
		return nil
	}
	modifiedParameters[parameterName] = struct{}{}
	switch v := value.(type) {
	case json.Number:
		d, err := decimal.NewFromString(v.String())
		if err != nil {
			return nil
		}
		return &d
	case float64:
		d := decimal.NewFromFloat(v)
		return &d
	case string:
		if strings.TrimSpace(v) == "" {
			return nil
		}
		return h.convertFromDecimal(v, parameterName, locale)
	}
	return nil
}

func (h *JSONParserHelper) ExtractIntegerWithLocaleNamed(parameterName string, element interface{}, modifiedParameters map[string]struct{}) *int {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	locale := h.ExtractLocaleValue(obj)
	return h.ExtractIntegerNamed(parameterName, obj, locale, modifiedParameters)
}

func (h *JSONParserHelper) ExtractIntegerNamed(parameterName string, element map[string]interface{}, locale string, modifiedParameters map[string]struct{}) *int {
	value, exists := element[parameterName]
	if !exists {
		return nil
	}
	modifiedParameters[parameterName] = struct{}{}
	valueAsString := toStringValue(value)
	if strings.TrimSpace(valueAsString) == "" {
		return nil
	}
	return h.convertToInteger(valueAsString, parameterName, locale)
}

// ExtractIntegerSansLocaleNamed extracts integers from unformatted strings
// ("1", "100002"), without locale-specific formatting.
func (h *JSONParserHelper) ExtractIntegerSansLocaleNamed(parameterName string, element interface{}, parametersPassedInRequest map[string]struct{}) *int {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	value, exists := obj[parameterName]
	if !exists {
		return nil
	}
	parametersPassedInRequest[parameterName] = struct{}{}
	stringValue := toStringValue(value)
	if strings.TrimSpace(stringValue) == "" {
		return nil
	}
	return h.convertToIntegerSansLocale(stringValue, parameterName)
}

func (h *JSONParserHelper) ExtractDateFormatParameter(element map[string]interface{}) string {
	if value, exists := element["dateFormat"]; exists {
		return toStringValue(value)
	}
	return ""
}

func (h *JSONParserHelper) ExtractTimeFormatParameter(element map[string]interface{}) string {
	if value, exists := element["timeFormat"]; exists {
		return toStringValue(value)
	}
	return ""
}

func (h *JSONParserHelper) ExtractMonthDayFormatParameter(element map[string]interface{}) string {
	if value, exists := element["monthDayFormat"]; exists {
		return toStringValue(value)
	}
	return ""
}

func (h *JSONParserHelper) ExtractLocaleParameter(element map[string]interface{}) string {
	if value, exists := element["locale"]; exists {
		return toStringValue(value)
	}
	return ""
}

func (h *JSONParserHelper) ExtractArrayNamed(parameterName string, element interface{}, parametersPassedInRequest map[string]struct{}) []string {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	value, exists := obj[parameterName]
	if !exists {
		return nil
	}
	parametersPassedInRequest[parameterName] = struct{}{}
	array, ok := value.([]interface{})
	if !ok {
		return nil
	}
	arrayValue := make([]string, len(array))
	for i, item := range array {
		arrayValue[i] = toStringValue(item)
	}
	return arrayValue
}

func (h *JSONParserHelper) ExtractJSONArrayNamed(parameterName string, element interface{}) []interface{} {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	value, exists := obj[parameterName]
	if !exists {
		return nil
	}
	array, _ := value.([]interface{})
	return array
}

func (h *JSONParserHelper) ExtractJSONObjectNamed(parameterName string, element interface{}) map[string]interface{} {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	value, exists := obj[parameterName]
	if !exists {
		return nil
	}
	object, _ := value.(map[string]interface{})
	return object
}

func (h *JSONParserHelper) ExtractLocalDateAsArrayNamed(parameterName string, element interface{}, parametersPassedInCommand map[string]struct{}) *time.Time {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	value, exists := obj[parameterName]
	if !exists {
		return nil
	}
	array, ok := value.([]interface{})
	if !ok || len(array) < 3 {
		return nil
	}
	parametersPassedInCommand[parameterName] = struct{}{}
	year := int(array[0].(float64))
	month := int(array[1].(float64))
	day := int(array[2].(float64))
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return &t
}

func (h *JSONParserHelper) ExtractMonthDayNamed(parameterName string, element interface{}) *time.Time {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	monthDayFormat := h.ExtractMonthDayFormatParameter(obj)
	locale := h.ExtractLocaleParameter(obj)
	return h.ExtractMonthDayNamedWithFormat(parameterName, obj, monthDayFormat, locale)
}

func (h *JSONParserHelper) ExtractMonthDayNamedWithFormat(parameterName string, element interface{}, monthDayFormat, locale string) *time.Time {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	value, exists := obj[parameterName]
	if !exists {
		return nil
	}
	valueAsString := toStringValue(value)
	if strings.TrimSpace(valueAsString) == "" {
		return nil
	}
	return ParseDateWithJavaPattern(valueAsString, monthDayFormat, locale)
}

func (h *JSONParserHelper) ExtractLocalDateNamed(parameterName string, element interface{}, parametersPassedInCommand map[string]struct{}) *time.Time {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	dateFormat := h.ExtractDateFormatParameter(obj)
	locale := h.ExtractLocaleParameter(obj)
	return h.ExtractLocalDateNamedWithFormat(parameterName, obj, dateFormat, locale, parametersPassedInCommand)
}

func (h *JSONParserHelper) ExtractLocalTimeNamed(parameterName string, element interface{}, parametersPassedInCommand map[string]struct{}) *time.Time {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	return h.ExtractLocalTimeNamedWithFormat(parameterName, element, h.ExtractTimeFormatParameter(obj), h.ExtractLocaleParameter(obj), parametersPassedInCommand)
}

func (h *JSONParserHelper) ExtractLocalDateTimeNamed(parameterName string, element interface{}, parametersPassedInCommand map[string]struct{}) *time.Time {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	return h.ExtractLocalDateTimeNamedWithFormat(parameterName, element, h.ExtractDateFormatParameter(obj), h.ExtractLocaleParameter(obj), parametersPassedInCommand)
}

func (h *JSONParserHelper) ExtractOffsetTimeNamed(parameterName string, element interface{}, parametersPassedInCommand map[string]struct{}) *time.Time {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	value, exists := obj[parameterName]
	if !exists {
		return nil
	}
	parametersPassedInCommand[parameterName] = struct{}{}
	timeValueAsString := toStringValue(value)
	if strings.TrimSpace(timeValueAsString) == "" {
		return nil
	}
	t, err := time.Parse("15:04:05Z07:00", timeValueAsString)
	if err != nil {
		// validation error: "validation.msg.invalid.time.format" —
		// "The parameter `<name>` is invalid. Expected ISO offset time format,
		// for example: HH:mm:ss+05:30"
		return nil
	}
	return &t
}

func (h *JSONParserHelper) ExtractLocalDateNamedWithFormat(parameterName string, element interface{}, dateFormat, locale string, parametersPassedInCommand map[string]struct{}) *time.Time {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	value, exists := obj[parameterName]
	if !exists {
		return nil
	}
	parametersPassedInCommand[parameterName] = struct{}{}
	valueAsString := toStringValue(value)
	if strings.TrimSpace(valueAsString) == "" {
		return nil
	}
	// convertFrom(valueAsString, parameterName, dateFormat, locale) — parse the
	// date with the Java dateFormat (the Java uses DateTimeFormatter with the
	// pattern + locale; Go uses time.Parse with a Go layout — a Java-pattern-to-
	// Go-layout conversion is needed, or a library that supports Java patterns)
	return ParseDateWithJavaPattern(valueAsString, dateFormat, locale)
}

func (h *JSONParserHelper) ExtractLocalTimeNamedWithFormat(parameterName string, element interface{}, timeFormat, locale string, parametersPassedInCommand map[string]struct{}) *time.Time {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	value, exists := obj[parameterName]
	if !exists {
		return nil
	}
	parametersPassedInCommand[parameterName] = struct{}{}
	timeValueAsString := toStringValue(value)
	if strings.TrimSpace(timeValueAsString) == "" {
		return nil
	}
	return ParseTimeWithJavaPattern(timeValueAsString, timeFormat)
}

func (h *JSONParserHelper) ExtractLocalDateTimeNamedWithFormat(parameterName string, element interface{}, dateFormat, locale string, parametersPassedInCommand map[string]struct{}) *time.Time {
	obj, ok := element.(map[string]interface{})
	if !ok {
		return nil
	}
	value, exists := obj[parameterName]
	if !exists {
		return nil
	}
	parametersPassedInCommand[parameterName] = struct{}{}
	valueAsString := toStringValue(value)
	if strings.TrimSpace(valueAsString) == "" {
		return nil
	}
	return ParseDateTimeWithJavaPattern(valueAsString, dateFormat, locale)
}

func (h *JSONParserHelper) convertToInteger(numericalValueFormatted, parameterName, locale string) *int {
	// Java: NumberFormat.getInstance(locale), DecimalFormat, ParseException
	// checks, the decimal-separator rejection, the double/integer equality check
	// — Go: strconv.Atoi (for the sans-locale path) or a locale-aware number
	// parse (golang.org/x/text/number) for the locale path
	v, err := strconv.Atoi(strings.TrimSpace(numericalValueFormatted))
	if err != nil {
		return nil
	}
	return &v
}

func (h *JSONParserHelper) convertToIntegerSansLocale(numericalValueFormatted, parameterName string) *int {
	v, err := strconv.Atoi(strings.TrimSpace(numericalValueFormatted))
	if err != nil {
		return nil
	}
	return &v
}

func (h *JSONParserHelper) convertFromDecimal(numericalValueFormatted, parameterName, locale string) *decimal.Decimal {
	d, err := decimal.NewFromString(strings.TrimSpace(numericalValueFormatted))
	if err != nil {
		return nil
	}
	return &d
}

func (h *JSONParserHelper) ExtractLocaleValue(object map[string]interface{}) string {
	if value, exists := object["locale"]; exists {
		return LocaleFromString(toStringValue(value)).Value
	}
	return ""
}

func toStringValue(v interface{}) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case int64:
		return strconv.FormatInt(t, 10)
	case bool:
		return strconv.FormatBool(t)
	case json.Number:
		return t.String()
	default:
		return ""
	}
}

// Placeholders for the Java-pattern date parsing (the Java uses
// DateTimeFormatter with the pattern + locale; Go's time.Parse uses Go layout
// strings — a Java-pattern-to-Go-layout converter or a library supporting Java
// patterns is needed).
func ParseDateWithJavaPattern(value, dateFormat, locale string) *time.Time     { return nil }
func ParseTimeWithJavaPattern(value, timeFormat string) *time.Time             { return nil }
func ParseDateTimeWithJavaPattern(value, dateFormat, locale string) *time.Time { return nil }
