package core

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DataValidatorBuilder mirrors org.apache.fineract.infrastructure.core.data.DataValidatorBuilder.
type DataValidatorBuilder struct {
	DataValidationErrors []ApiParameterError
	resource             string
	parameter            string
	arrayPart            string
	arrayIndex           *int
	value                any
	ignoreNullValue      bool
}

func NewDataValidatorBuilder(errs []ApiParameterError) *DataValidatorBuilder {
	if errs == nil {
		errs = []ApiParameterError{}
	}
	return &DataValidatorBuilder{DataValidationErrors: errs}
}

func (b *DataValidatorBuilder) Reset() *DataValidatorBuilder {
	return &DataValidatorBuilder{
		DataValidationErrors: b.DataValidationErrors,
		resource:             b.resource,
	}
}

func (b *DataValidatorBuilder) Merge(other *DataValidatorBuilder) {
	b.DataValidationErrors = append(b.DataValidationErrors, other.DataValidationErrors...)
}

func (b *DataValidatorBuilder) HasError() bool { return len(b.DataValidationErrors) > 0 }

func (b *DataValidatorBuilder) Resource(r string) *DataValidatorBuilder {
	b.resource = r
	return b
}

func (b *DataValidatorBuilder) Parameter(p string) *DataValidatorBuilder {
	b.parameter = p
	return b
}

func (b *DataValidatorBuilder) Value(v any) *DataValidatorBuilder {
	b.value = normalizeValue(v)
	return b
}

// normalizeValue mirrors Java's nullable wrapper objects: a typed nil pointer is null.
func normalizeValue(v any) any {
	if v == nil {
		return nil
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return nil
		}
		return rv.Elem().Interface()
	}
	return v
}

func (b *DataValidatorBuilder) IgnoreIfNull() *DataValidatorBuilder {
	b.ignoreNullValue = true
	return b
}

func isBlank(s string) bool { return strings.TrimSpace(s) == "" }

func (b *DataValidatorBuilder) valueString() string {
	if b.value == nil {
		return ""
	}
	return fmt.Sprint(b.value)
}

var _ = reflect.TypeOf(0)

func (b *DataValidatorBuilder) mandatoryParameterName() string {
	if b.arrayIndex != nil && b.arrayPart != "" {
		return fmt.Sprintf("%s[%d][%s]", b.parameter, *b.arrayIndex, b.arrayPart)
	}
	return b.parameter
}

func (b *DataValidatorBuilder) mandatoryErrorCode() string {
	part := ""
	if b.arrayIndex != nil && b.arrayPart != "" {
		part = "." + b.arrayPart
	}
	return "validation.msg." + b.resource + "." + b.parameter + part + ".cannot.be.blank"
}

func (b *DataValidatorBuilder) add(err ApiParameterError) {
	b.DataValidationErrors = append(b.DataValidationErrors, err)
}

func (b *DataValidatorBuilder) FailWithCode(code string, args ...any) {
	validationCode := "validation.msg." + b.resource + "." + b.parameter + "." + code
	b.add(ParameterError(validationCode, "Failed data validation due to: "+code+".", b.parameter,
		append([]any{b.value}, args...)...))
}

func (b *DataValidatorBuilder) FailWithCodeAndMessage(code, message string, args ...any) {
	validationCode := "validation.msg." + b.resource + "." + b.parameter + "." + code
	b.add(ParameterError(validationCode, message, b.parameter, append([]any{b.value}, args...)...))
}

func (b *DataValidatorBuilder) FailWithExactCodeAndMessage(code, message string, args ...any) {
	b.add(ParameterError(code, message, b.parameter, args...))
}

func (b *DataValidatorBuilder) FailWithCodeNoParameterAddedToErrorCode(code string, args ...any) {
	validationCode := "validation.msg." + b.resource + "." + code
	b.add(ParameterError(validationCode, "Failed data validation due to: "+code+".", b.parameter,
		append([]any{b.value}, args...)...))
}

func (b *DataValidatorBuilder) NotNull() *DataValidatorBuilder {
	if b.value == nil && !b.ignoreNullValue {
		name := b.mandatoryParameterName()
		b.add(ParameterError(b.mandatoryErrorCode(), "The parameter `"+name+"` is mandatory.", name, b.arrayIndex))
	}
	return b
}

func (b *DataValidatorBuilder) NotBlank() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value == nil || isBlank(b.valueString()) {
		name := b.mandatoryParameterName()
		b.add(ParameterError(b.mandatoryErrorCode(), "The parameter `"+name+"` is mandatory.", name, b.arrayIndex))
	}
	return b
}

func (b *DataValidatorBuilder) NotExceedingLengthOf(max int) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil && len(strings.TrimSpace(b.valueString())) > max {
		code := "validation.msg." + b.resource + "." + b.parameter + ".exceeds.max.length"
		msg := fmt.Sprintf("The parameter `%s` exceeds max length of %d.", b.parameter, max)
		b.add(ParameterError(code, msg, b.parameter, max, b.valueString()))
	}
	return b
}

func (b *DataValidatorBuilder) InMinMaxRange(min, max int) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		n, err := strconv.Atoi(b.valueString())
		if err == nil && (n < min || n > max) {
			code := "validation.msg." + b.resource + "." + b.parameter + ".is.not.within.expected.range"
			msg := fmt.Sprintf("The parameter `%s` must be between %d and %d.", b.parameter, min, max)
			b.add(ParameterError(code, msg, b.parameter, n, min, max))
		}
	}
	return b
}

func (b *DataValidatorBuilder) IntegerGreaterThanZero() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		n, err := strconv.Atoi(b.valueString())
		if err != nil {
			code := "validation.msg." + b.resource + "." + b.parameter + ".not.a.number"
			b.add(ParameterError(code, "The parameter `"+b.parameter+"` must be a number.", b.parameter))
		} else if n < 1 {
			code := "validation.msg." + b.resource + "." + b.parameter + ".not.greater.than.zero"
			msg := "The parameter `" + b.parameter + "` must be greater than 0."
			b.add(ParameterError(code, msg, b.parameter, n, 0))
		}
	}
	return b
}

func (b *DataValidatorBuilder) LongGreaterThanZero() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		n, err := strconv.ParseInt(b.valueString(), 10, 64)
		if err != nil {
			code := "validation.msg." + b.resource + "." + b.parameter + ".not.a.number"
			b.add(ParameterError(code, "The parameter `"+b.parameter+"` must be a number.", b.parameter))
		} else if n < 1 {
			code := "validation.msg." + b.resource + "." + b.parameter + ".not.greater.than.zero"
			msg := "The parameter `" + b.parameter + "` must be greater than 0."
			b.add(ParameterError(code, msg, b.parameter, n, 0))
		}
	}
	return b
}

func (b *DataValidatorBuilder) TrueOrFalseRequired(v any) *DataValidatorBuilder {
	if v != nil {
		s := fmt.Sprint(v)
		if !strings.EqualFold(s, "true") && !strings.EqualFold(s, "false") {
			code := "validation.msg." + b.resource + "." + b.parameter + ".must.be.true.or.false"
			msg := "The parameter `" + b.parameter + "` must be set as true or false."
			b.add(ParameterError(code, msg, b.parameter))
		}
	}
	return b
}

func (b *DataValidatorBuilder) AnyOfNotNull(values ...any) *DataValidatorBuilder {
	hasData := false
	for _, v := range values {
		if v != nil {
			hasData = true
			break
		}
	}
	if !hasData {
		code := "validation.msg." + b.resource + ".no.parameters.for.update"
		b.add(ParameterError(code, "No parameters passed for update.", "id"))
	}
	return b
}

func (b *DataValidatorBuilder) MustBeBlankWhenParameterProvided(name string, other any) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value == nil && other != nil {
		return b
	}
	if b.value != nil && isBlank(b.valueString()) && other != nil && !isBlank(fmt.Sprint(other)) {
		return b
	}
	code := "validation.msg." + b.resource + "." + b.parameter + ".cannot.also.be.provided.when." + name + ".is.populated"
	msg := "The parameter `" + b.parameter + "` cannot also be provided when `" + name + "` is populated."
	b.add(ParameterError(code, msg, b.parameter, b.value, name, other))
	return b
}

func (b *DataValidatorBuilder) MatchesRegularExpression(expression string) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		matched, err := regexp.MatchString(expression, b.valueString())
		if err != nil || !matched {
			code := "validation.msg." + b.resource + "." + b.parameter + ".does.not.match.regexp"
			msg := "The parameter `" + b.parameter + "` must match the provided regular expression [ " + expression + " ] ."
			b.add(ParameterError(code, msg, b.parameter, b.value, expression))
		}
	}
	return b
}

// ValidateDateBeforeOrEqual mirrors DataValidatorBuilder.validateDateBeforeOrEqual.
func (b *DataValidatorBuilder) ValidateDateBeforeOrEqual(date *time.Time) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil && date != nil {
		v, ok := b.value.(time.Time)
		if ok && v.After(*date) {
			code := "validation.msg." + b.resource + "." + b.parameter + ".is.greater.than.date"
			msg := "The parameter `" + b.parameter + "` must be less than or equal to the provided date " + date.Format("2006-01-02")
			b.add(ParameterError(code, msg, b.parameter, v.Format("2006-01-02"), date.Format("2006-01-02")))
		}
	}
	return b
}

func (b *DataValidatorBuilder) ValidateDateBefore(date *time.Time) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil && date != nil {
		v, ok := b.value.(time.Time)
		if ok && date.Before(v) {
			code := "validation.msg." + b.resource + "." + b.parameter + ".is.greater.than.date"
			msg := "The parameter `" + b.parameter + "` must be less than the provided date" + date.Format("2006-01-02")
			b.add(ParameterError(code, msg, b.parameter, v.Format("2006-01-02"), date.Format("2006-01-02")))
		}
	}
	return b
}

// ValidJavaDateFormatPattern mirrors java.time.format.DateTimeFormatter.ofPattern validation
// for the date patterns accepted by Fineract (e.g. "dd MMMM yyyy", "yyyy-MM-dd", "MM/dd/yyyy").
func ValidJavaDateFormatPattern(pattern string) bool {
	inQuote := false
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		if c == '\'' {
			if i+1 < len(pattern) && pattern[i+1] == '\'' {
				i++
				continue
			}
			inQuote = !inQuote
			continue
		}
		if inQuote {
			continue
		}
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			switch c {
			case 'y', 'Y', 'u', 'M', 'L', 'd', 'D', 'E', 'F', 'g', 'a', 'h', 'H', 'K', 'k', 'm', 's', 'S', 'n', 'N', 'w', 'W', 'e', 'c', 'G', 'q', 'Q', 'x', 'X', 'z', 'Z', 'O', 'V', 'B', 'b', 'A', 'U', 'j', 'J', 'C', 'p', 'P', 'v', 'I':
			default:
				return false
			}
		}
	}
	return !inQuote
}

func (b *DataValidatorBuilder) ValidDateTimeFormatPattern() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if pattern, ok := b.value.(string); ok && !isBlank(pattern) {
		if !ValidJavaDateFormatPattern(pattern) {
			code := "validation.msg." + b.resource + "." + b.parameter + ".invalid.dateFormat.pattern"
			msg := "The parameter `" + b.parameter + "` has an invalid date/time pattern: `" + pattern + "`."
			b.add(ParameterError(code, msg, b.parameter, pattern))
		}
	}
	return b
}

func (b *DataValidatorBuilder) JSONArrayNotEmpty(items []any) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if items != nil && len(items) == 0 {
		code := "validation.msg." + b.resource + "." + b.parameter + ".cannot.be.empty"
		msg := "The parameter `" + b.parameter + "` cannot be empty. You must select at least one."
		b.add(ParameterError(code, msg, b.parameter))
	}
	return b
}
