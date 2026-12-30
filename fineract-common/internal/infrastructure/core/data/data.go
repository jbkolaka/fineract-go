package data

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	core "github.com/jbkolaka/fineract-go/fineract-common/core"
)

// APIParameterError aliases the shared core validation error type.
type APIParameterError = core.ApiParameterError

// EnumOptionData mirrors org.apache.fineract.infrastructure.core.data.EnumOptionData.
type EnumOptionData struct {
	IDValue    int64  `json:"id"`
	CodeValue  string `json:"code"`
	ValueValue string `json:"value"`
}

func NewEnumOptionData(id int64, code, value string) *EnumOptionData {
	return &EnumOptionData{IDValue: id, CodeValue: code, ValueValue: value}
}

func (e *EnumOptionData) ID() int64 {
	if e == nil {
		return 0
	}
	return e.IDValue
}

func (e *EnumOptionData) Code() string {
	if e == nil {
		return ""
	}
	return e.CodeValue
}

func (e *EnumOptionData) Value() string {
	if e == nil {
		return ""
	}
	return e.ValueValue
}

// CommandProcessingResult aliases the shared core result type.
type CommandProcessingResult = core.CommandProcessingResult

// CommandProcessingResultBuilder constructs CommandProcessingResult values.
type CommandProcessingResultBuilder struct {
	result *core.CommandProcessingResult
}

func NewCommandProcessingResultBuilder() *CommandProcessingResultBuilder {
	return &CommandProcessingResultBuilder{result: &core.CommandProcessingResult{}}
}

func (b *CommandProcessingResultBuilder) WithCommandID(commandID *int64) *CommandProcessingResultBuilder {
	b.result.CommandID = commandID
	return b
}

func (b *CommandProcessingResultBuilder) WithEntityID(entityID int64) *CommandProcessingResultBuilder {
	b.result.ResourceID = &entityID
	b.result.ResourceIdentifier = strconv.FormatInt(entityID, 10)
	return b
}

func (b *CommandProcessingResultBuilder) WithResourceID(resourceID int64) *CommandProcessingResultBuilder {
	b.result.ResourceID = &resourceID
	return b
}

func (b *CommandProcessingResultBuilder) WithSubEntityID(subEntityID int64) *CommandProcessingResultBuilder {
	b.result.SubResourceID = &subEntityID
	return b
}

func (b *CommandProcessingResultBuilder) With(changes map[string]any) *CommandProcessingResultBuilder {
	b.result.Changes = changes
	return b
}

func (b *CommandProcessingResultBuilder) WithOfficeID(officeID int64) *CommandProcessingResultBuilder {
	b.result.OfficeID = &officeID
	return b
}

func (b *CommandProcessingResultBuilder) WithClientID(clientID int64) *CommandProcessingResultBuilder {
	b.result.ClientID = &clientID
	return b
}

func (b *CommandProcessingResultBuilder) WithLoanID(loanID int64) *CommandProcessingResultBuilder {
	b.result.LoanID = &loanID
	return b
}

func (b *CommandProcessingResultBuilder) WithSavingsID(savingsID int64) *CommandProcessingResultBuilder {
	b.result.SavingsID = &savingsID
	return b
}

func (b *CommandProcessingResultBuilder) Build() *core.CommandProcessingResult {
	return b.result
}

// DataValidatorBuilder mirrors org.apache.fineract.infrastructure.core.data.DataValidatorBuilder.
type DataValidatorBuilder struct {
	DataValidationErrors *[]*APIParameterError
	resource             string
	parameter            string
	value                any
	ignoreNullValue      bool
}

func NewDataValidatorBuilder(errs *[]*APIParameterError) *DataValidatorBuilder {
	if errs == nil {
		var local []*APIParameterError
		errs = &local
	}
	if *errs == nil {
		*errs = []*APIParameterError{}
	}
	return &DataValidatorBuilder{DataValidationErrors: errs}
}

func (b *DataValidatorBuilder) Reset() *DataValidatorBuilder {
	b.parameter = ""
	b.value = nil
	b.ignoreNullValue = false
	return b
}

func (b *DataValidatorBuilder) Resource(r string) *DataValidatorBuilder {
	b.resource = r
	return b
}

func (b *DataValidatorBuilder) Parameter(p string) *DataValidatorBuilder {
	b.parameter = p
	return b
}

func (b *DataValidatorBuilder) Value(v any) *DataValidatorBuilder {
	if v != nil {
		rv := reflect.ValueOf(v)
		if rv.Kind() == reflect.Pointer {
			if rv.IsNil() {
				b.value = nil
				return b
			}
			b.value = rv.Elem().Interface()
			return b
		}
	}
	b.value = v
	return b
}

func (b *DataValidatorBuilder) IgnoreIfNull() *DataValidatorBuilder {
	b.ignoreNullValue = true
	return b
}

func (b *DataValidatorBuilder) add(e APIParameterError) {
	if b.DataValidationErrors == nil {
		return
	}
	*b.DataValidationErrors = append(*b.DataValidationErrors, &e)
}

func (b *DataValidatorBuilder) FailWithCode(code string, args ...any) {
	validationCode := "validation.msg." + b.resource + "." + b.parameter + "." + code
	b.add(core.ParameterError(validationCode, "Failed data validation due to: "+code+".", b.parameter, append([]any{b.value}, args...)...))
}

func (b *DataValidatorBuilder) NotNull() *DataValidatorBuilder {
	if b.value == nil && !b.ignoreNullValue {
		code := "validation.msg." + b.resource + "." + b.parameter + ".cannot.be.blank"
		b.add(core.ParameterError(code, fmt.Sprintf("The parameter `%s` is mandatory.", b.parameter), b.parameter, b.value))
	}
	return b
}

func (b *DataValidatorBuilder) NotBlank() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value == nil || strings.TrimSpace(fmt.Sprint(b.value)) == "" {
		code := "validation.msg." + b.resource + "." + b.parameter + ".cannot.be.blank"
		b.add(core.ParameterError(code, fmt.Sprintf("The parameter `%s` is mandatory.", b.parameter), b.parameter, b.value))
	}
	return b
}

func (b *DataValidatorBuilder) IntegerGreaterThanZero() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value == nil {
		return b
	}
	n, err := strconv.Atoi(fmt.Sprint(b.value))
	if err != nil {
		code := "validation.msg." + b.resource + "." + b.parameter + ".not.a.number"
		b.add(core.ParameterError(code, fmt.Sprintf("The parameter `%s` must be a number.", b.parameter), b.parameter, b.value))
	} else if n < 1 {
		code := "validation.msg." + b.resource + "." + b.parameter + ".not.greater.than.zero"
		b.add(core.ParameterError(code, fmt.Sprintf("The parameter `%s` must be greater than 0.", b.parameter), b.parameter, n, 0))
	}
	return b
}

func (b *DataValidatorBuilder) NotExceedingLengthOf(max int) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value == nil {
		return b
	}
	value := strings.TrimSpace(fmt.Sprint(b.value))
	if len(value) > max {
		code := "validation.msg." + b.resource + "." + b.parameter + ".exceeds.max.length"
		msg := fmt.Sprintf("The parameter `%s` exceeds max length of %d.", b.parameter, max)
		b.add(core.ParameterError(code, msg, b.parameter, max, value))
	}
	return b
}

func (b *DataValidatorBuilder) ValidateForBooleanValue() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value == nil {
		return b
	}
	switch v := b.value.(type) {
	case bool:
		return b
	case string:
		if _, err := strconv.ParseBool(strings.TrimSpace(v)); err == nil {
			return b
		}
	}
	code := "validation.msg." + b.resource + "." + b.parameter + ".must.be.true.or.false"
	b.add(core.ParameterError(code, fmt.Sprintf("The parameter `%s` must be set as true or false.", b.parameter), b.parameter, b.value))
	return b
}

func (b *DataValidatorBuilder) InMinMaxRange(min, max int) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value == nil {
		return b
	}
	n, err := strconv.Atoi(fmt.Sprint(b.value))
	if err == nil && (n < min || n > max) {
		code := "validation.msg." + b.resource + "." + b.parameter + ".is.not.within.expected.range"
		msg := fmt.Sprintf("The parameter `%s` must be between %d and %d.", b.parameter, min, max)
		b.add(core.ParameterError(code, msg, b.parameter, n, min, max))
	}
	return b
}

func (b *DataValidatorBuilder) IsOneOfTheseValues(values map[int]struct{}) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value == nil {
		return b
	}
	n, err := strconv.Atoi(fmt.Sprint(b.value))
	if err != nil {
		return b
	}
	if _, ok := values[n]; !ok {
		code := "validation.msg." + b.resource + "." + b.parameter + ".is.not.one.of.expected.values"
		b.add(core.ParameterError(code, fmt.Sprintf("The parameter `%s` must be one of the permitted values.", b.parameter), b.parameter, n))
	}
	return b
}

func (b *DataValidatorBuilder) AnyOfNotNull(values ...any) *DataValidatorBuilder {
	for _, v := range values {
		if v != nil {
			return b
		}
		rv := reflect.ValueOf(v)
		if rv.IsValid() && rv.Kind() == reflect.Pointer && !rv.IsNil() {
			return b
		}
	}
	code := "validation.msg." + b.resource + ".no.parameters.for.update"
	b.add(core.ParameterError(code, "No parameters passed for update.", "id"))
	return b
}

// FailWithCodeAndMessage reports a validation failure with an explicit message.
func (b *DataValidatorBuilder) FailWithCodeAndMessage(code, message string) *DataValidatorBuilder {
	validationCode := "validation.msg." + b.resource + "." + b.parameter + "." + code
	b.add(core.ParameterError(validationCode, message, b.parameter, b.value))
	return b
}

// ZeroOrPositiveAmount requires a positive integer value (zero is not allowed).
func (b *DataValidatorBuilder) ZeroOrPositiveAmount() *DataValidatorBuilder {
	if b.value == nil && !b.ignoreNullValue {
		code := "validation.msg." + b.resource + "." + b.parameter + ".cannot.be.blank"
		b.add(core.ParameterError(code, fmt.Sprintf("The parameter `%s` must be positive.", b.parameter), b.parameter, b.value))
		return b
	}
	if b.value == nil {
		return b
	}
	n, err := strconv.Atoi(fmt.Sprint(b.value))
	if err != nil || n <= 0 {
		code := "validation.msg." + b.resource + "." + b.parameter + ".not.greater.than.zero"
		b.add(core.ParameterError(code, fmt.Sprintf("The parameter `%s` must be greater than 0.", b.parameter), b.parameter, b.value))
	}
	return b
}

// IsOneOfTheseStringValues requires the value to be one of the given strings.
func (b *DataValidatorBuilder) IsOneOfTheseStringValues(values []string) *DataValidatorBuilder {
	if b.value == nil && !b.ignoreNullValue {
		code := "validation.msg." + b.resource + "." + b.parameter + ".cannot.be.blank"
		b.add(core.ParameterError(code, fmt.Sprintf("The parameter `%s` must not be blank.", b.parameter), b.parameter, b.value))
		return b
	}
	if b.value == nil {
		return b
	}
	matched := false
	for _, v := range values {
		if fmt.Sprint(b.value) == v {
			matched = true
			break
		}
	}
	if !matched {
		code := "validation.msg." + b.resource + "." + b.parameter + ".is.not.one.of.expected.values"
		b.add(core.ParameterError(code, fmt.Sprintf("The parameter `%s` must be one of the permitted values.", b.parameter), b.parameter, b.value))
	}
	return b
}
