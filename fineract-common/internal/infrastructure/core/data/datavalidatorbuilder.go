package data

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	coredomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
)

const validInputSeparator = "_"

// DataValidatorBuilder builds up a chain of validation errors.
type DataValidatorBuilder struct {
	DataValidationErrors []*APIParameterError
	resource             string
	parameter            string
	arrayPart            string
	arrayIndex           *int
	value                interface{}
	ignoreNullValue      bool
}

// NewDataValidatorBuilder starts a new validation chain.
func NewDataValidatorBuilder() *DataValidatorBuilder {
	return &DataValidatorBuilder{DataValidationErrors: make([]*APIParameterError, 0)}
}

// NewDataValidatorBuilderWithErrors continues an existing validation chain.
func NewDataValidatorBuilderWithErrors(dataValidationErrors []*APIParameterError) *DataValidatorBuilder {
	return &DataValidatorBuilder{DataValidationErrors: dataValidationErrors}
}

func (b *DataValidatorBuilder) Reset() *DataValidatorBuilder {
	return NewDataValidatorBuilderWithErrors(b.DataValidationErrors).Resource(b.resource)
}

func (b *DataValidatorBuilder) Merge(other *DataValidatorBuilder) {
	b.DataValidationErrors = append(b.DataValidationErrors, other.DataValidationErrors...)
}

func (b *DataValidatorBuilder) HasError() bool {
	return len(b.DataValidationErrors) > 0
}

func (b *DataValidatorBuilder) Resource(resource string) *DataValidatorBuilder {
	b.resource = resource
	return b
}

func (b *DataValidatorBuilder) Parameter(parameter string) *DataValidatorBuilder {
	b.parameter = parameter
	return b
}

func (b *DataValidatorBuilder) ParameterAtIndexArray(arrayPart string, arrayIndex *int) *DataValidatorBuilder {
	b.arrayPart = arrayPart
	b.arrayIndex = arrayIndex
	return b
}

func (b *DataValidatorBuilder) Value(value interface{}) *DataValidatorBuilder {
	b.value = value
	return b
}

func (b *DataValidatorBuilder) IgnoreIfNull() *DataValidatorBuilder {
	b.ignoreNullValue = true
	return b
}

func (b *DataValidatorBuilder) AndNotBlank(linkedParameterName, linkedValue string) *DataValidatorBuilder {
	if b.value == nil && linkedValue == "" && b.ignoreNullValue {
		return b
	}
	if strings.TrimSpace(linkedValue) == "" {
		validationErrorCode := "validation.msg." + b.resource + "." + linkedParameterName + ".cannot.be.empty.when." + b.parameter + ".is.populated"
		defaultEnglishMessage := "The parameter `" + linkedParameterName + "` cannot be empty when " + b.parameter + " is populated."
		error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, linkedParameterName, linkedValue, b.value)
		b.DataValidationErrors = append(b.DataValidationErrors, error)
	}
	return b
}

func (b *DataValidatorBuilder) FailWithCode(errorCode string, defaultUserMessageArgs ...interface{}) {
	validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + "." + errorCode
	error := APIParameterErrorParameterError(validationErrorCode, "Failed data validation due to: "+errorCode+".", b.parameter, b.value, defaultUserMessageArgs)
	b.DataValidationErrors = append(b.DataValidationErrors, error)
}

func (b *DataValidatorBuilder) FailWithCodeAndMessage(errorCode, defaultEnglishMessage string, defaultUserMessageArgs ...interface{}) {
	validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + "." + errorCode
	error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, b.value, defaultUserMessageArgs)
	b.DataValidationErrors = append(b.DataValidationErrors, error)
}

func (b *DataValidatorBuilder) FailWithExactCodeAndMessage(errorCode, defaultEnglishMessage string, defaultUserMessageArgs ...interface{}) {
	error := APIParameterErrorParameterError(errorCode, defaultEnglishMessage, b.parameter, defaultUserMessageArgs)
	b.DataValidationErrors = append(b.DataValidationErrors, error)
}

func (b *DataValidatorBuilder) FailWithCodeNoParameterAddedToErrorCode(errorCode string, defaultUserMessageArgs ...interface{}) {
	validationErrorCode := "validation.msg." + b.resource + "." + errorCode
	defaultEnglishMessage := "Failed data validation due to: " + errorCode + "."
	error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, b.value, defaultUserMessageArgs)
	b.DataValidationErrors = append(b.DataValidationErrors, error)
}

func (b *DataValidatorBuilder) EqualToParameter(linkedParameterName string, linkedValue interface{}) *DataValidatorBuilder {
	if b.value == nil && linkedValue == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil && b.value != linkedValue {
		validationErrorCode := "validation.msg." + b.resource + "." + linkedParameterName + ".not.equal.to." + b.parameter
		defaultEnglishMessage := "The parameter `" + linkedParameterName + "` is not equal to " + b.parameter + "."
		error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, linkedParameterName, linkedValue, b.value)
		b.DataValidationErrors = append(b.DataValidationErrors, error)
	}
	return b
}

func (b *DataValidatorBuilder) NotSameAsParameter(linkedParameterName string, linkedValue interface{}) *DataValidatorBuilder {
	if b.value == nil && linkedValue == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil && b.value == linkedValue {
		validationErrorCode := "validation.msg." + b.resource + "." + linkedParameterName + ".same.as." + b.parameter
		defaultEnglishMessage := "The parameter `" + linkedParameterName + "` is same as " + b.parameter + "."
		error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, linkedParameterName, linkedValue, b.value)
		b.DataValidationErrors = append(b.DataValidationErrors, error)
	}
	return b
}

func (b *DataValidatorBuilder) TrueOrFalseRequired(trueOrFalseField interface{}) *DataValidatorBuilder {
	if trueOrFalseField != nil {
		s := strings.ToLower(trueOrFalseField.(string))
		if s != "true" && s != "false" {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".must.be.true.or.false"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be set as true or false."
			error := APIParameterErrorParameterErrorSimple(validationErrorCode, defaultEnglishMessage, b.parameter)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) NotNull() *DataValidatorBuilder {
	if b.value == nil && !b.ignoreNullValue {
		realParameterName := b.mandatoryParameterName()
		defaultEnglishMessage := "The parameter `" + realParameterName + "` is mandatory."
		error := APIParameterErrorParameterError(b.mandatoryErrorCode(), defaultEnglishMessage, realParameterName, b.arrayIndex)
		b.DataValidationErrors = append(b.DataValidationErrors, error)
	}
	return b
}

func (b *DataValidatorBuilder) isArrayElement() bool {
	return b.arrayIndex != nil && strings.TrimSpace(b.arrayPart) != ""
}

func (b *DataValidatorBuilder) mandatoryParameterName() string {
	if b.isArrayElement() {
		return b.parameter + "[" + strconv.Itoa(*b.arrayIndex) + "][" + b.arrayPart + "]"
	}
	return b.parameter
}

func (b *DataValidatorBuilder) mandatoryErrorCode() string {
	suffix := ""
	if b.isArrayElement() {
		suffix = "." + b.arrayPart
	}
	return "validation.msg." + b.resource + "." + b.parameter + suffix + ".cannot.be.blank"
}

func (b *DataValidatorBuilder) NotBlank() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value == nil || strings.TrimSpace(b.value.(string)) == "" {
		realParameterName := b.mandatoryParameterName()
		defaultEnglishMessage := "The parameter `" + realParameterName + "` is mandatory."
		error := APIParameterErrorParameterError(b.mandatoryErrorCode(), defaultEnglishMessage, realParameterName, b.arrayIndex)
		b.DataValidationErrors = append(b.DataValidationErrors, error)
	}
	return b
}

func (b *DataValidatorBuilder) NotExceedingLengthOf(maxLength int) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil && len(strings.TrimSpace(b.value.(string))) > maxLength {
		validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".exceeds.max.length"
		defaultEnglishMessage := "The parameter `" + b.parameter + "` exceeds max length of " + strconv.Itoa(maxLength) + "."
		error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, maxLength, b.value.(string))
		b.DataValidationErrors = append(b.DataValidationErrors, error)
	}
	return b
}

func (b *DataValidatorBuilder) NotExceedingListLengthOf(maxLength int) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if list, ok := b.value.([]interface{}); ok && len(list) > maxLength {
		validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".exceeds.max.length.allowed"
		defaultEnglishMessage := "The parameter `" + b.parameter + "` exceeds allowed max length of " + strconv.Itoa(maxLength) + "."
		error := APIParameterErrorParameterErrorSimple(validationErrorCode, defaultEnglishMessage, b.parameter)
		b.DataValidationErrors = append(b.DataValidationErrors, error)
	}
	return b
}

func (b *DataValidatorBuilder) InMinMaxRange(min, max int) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		number, _ := strconv.Atoi(b.value.(string))
		if number < min || number > max {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".is.not.within.expected.range"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be between " + strconv.Itoa(min) + " and " + strconv.Itoa(max) + "."
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, number, min, max)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) IsOneOfTheseValues(values ...interface{}) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	found := false
	for _, v := range values {
		if b.value == v {
			found = true
			break
		}
	}
	if !found {
		valuesList := make([]string, 0, len(values))
		for _, v := range values {
			valuesList = append(valuesList, toString(v))
		}
		valuesListStr := strings.Join(valuesList, ", ")
		validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".is.not.one.of.expected.enumerations"
		defaultEnglishMessage := "The parameter `" + b.parameter + "` must be one of [ " + valuesListStr + " ] " + "."
		error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, b.value, values)
		b.DataValidationErrors = append(b.DataValidationErrors, error)
	}
	return b
}

func (b *DataValidatorBuilder) IsOneOfTheseStringValues(valuesList []string) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	valuesListLowercase := make(map[string]struct{}, len(valuesList))
	for _, v := range valuesList {
		valuesListLowercase[strings.ToLower(v)] = struct{}{}
	}
	if b.value == nil {
		// treat as not found
	} else if _, ok := valuesListLowercase[strings.ToLower(toString(b.value))]; ok {
		return b
	}
	valuesListStr := strings.Join(valuesList, ", ")
	validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".is.not.one.of.expected.enumerations"
	defaultEnglishMessage := "The parameter `" + b.parameter + "` must be one of [ " + valuesListStr + " ] " + "."
	error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, b.value, valuesList)
	b.DataValidationErrors = append(b.DataValidationErrors, error)
	return b
}

func (b *DataValidatorBuilder) IsOneOfTheseStringValuesVar(values ...interface{}) *DataValidatorBuilder {
	list := make([]string, 0, len(values))
	for _, v := range values {
		list = append(list, toString(v))
	}
	return b.IsOneOfTheseStringValues(list)
}

func (b *DataValidatorBuilder) IsNotOneOfTheseValues(values ...interface{}) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		for _, v := range values {
			if b.value == v {
				valuesList := make([]string, 0, len(values))
				for _, vv := range values {
					valuesList = append(valuesList, toString(vv))
				}
				valuesListStr := strings.Join(valuesList, ", ")
				validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".is.one.of.unwanted.enumerations"
				defaultEnglishMessage := "The parameter `" + b.parameter + "` must not be any of [ " + valuesListStr + " ] " + "."
				error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, b.value, values)
				b.DataValidationErrors = append(b.DataValidationErrors, error)
				break
			}
		}
	}
	return b
}

func (b *DataValidatorBuilder) PositiveAmount() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		number, _ := strconv.ParseFloat(toString(b.value), 64)
		if number <= 0 {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".not.greater.than.zero"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be greater than 0."
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, number, 0)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) Percentage() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		number, _ := strconv.ParseFloat(toString(b.value), 64)
		if number <= 0 {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".not.greater.than.zero"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be greater than 0."
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, number, 0)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
		if number > 100 {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".greater.than.one.hundred"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be not greater than 100."
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, number, 0)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) ZeroOrPositiveAmount() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		number, _ := strconv.ParseFloat(toString(b.value), 64)
		if number < 0 {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".not.zero.or.greater"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be greater than or equal to 0."
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, number, 0)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) IntegerZeroOrGreater() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		number, _ := strconv.Atoi(toString(b.value))
		if number < 0 {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".not.zero.or.greater"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be zero or greater."
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, number, 0)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) IntegerGreaterThanZero() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		number, _ := strconv.Atoi(toString(b.value))
		if number < 1 {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".not.greater.than.zero"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be greater than 0."
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, number, 0)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) IntegerGreaterThanNumber(number int) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		intValue, _ := strconv.Atoi(toString(b.value))
		if intValue < number+1 {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".not.greater.than.specified.number"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be greater than " + strconv.Itoa(number)
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, intValue, number)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) IntegerEqualToOrGreaterThanNumber(number int) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		intValue, _ := strconv.Atoi(toString(b.value))
		if intValue < number {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".not.equal.to.or.greater.than.specified.number"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be equal to or greater than" + strconv.Itoa(number)
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, intValue, number)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) IntegerSameAsNumber(number int) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		intValue, _ := strconv.Atoi(toString(b.value))
		if intValue != number {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".not.equal.to.specified.number"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be same as " + strconv.Itoa(number)
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, intValue, number)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) IntegerInMultiplesOfNumber(number int) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		intValue, _ := strconv.Atoi(toString(b.value))
		if intValue < number || intValue%number != 0 {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".not.in.multiples.of.specified.number"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be multiples of " + strconv.Itoa(number)
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, intValue, number)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) LongGreaterThanZero() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		number, err := strconv.ParseInt(toString(b.value), 10, 64)
		if err != nil {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".not.a.number"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be a number."
			b.DataValidationErrors = append(b.DataValidationErrors, APIParameterErrorParameterErrorSimple(validationErrorCode, defaultEnglishMessage, b.parameter))
			return b
		}
		if number < 1 {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".not.greater.than.zero"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be greater than 0."
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, number, 0)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) LongZeroOrGreater() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		number, _ := strconv.ParseInt(toString(b.value), 10, 64)
		if number < 0 {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".not.equal.or.greater.than.zero"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be equal or greater than 0."
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, number, 0)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) LongGreaterThanNumber(number int64) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		longValue, _ := strconv.ParseInt(toString(b.value), 10, 64)
		if longValue < number+1 {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".not.greater.than.specified.number"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be greater than " + strconv.FormatInt(number, 10)
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, longValue, number)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) ArrayNotEmpty() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	array, ok := b.value.([]interface{})
	if !ok || len(array) == 0 {
		validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".cannot.be.empty"
		defaultEnglishMessage := "The parameter `" + b.parameter + "` cannot be empty. You must select at least one."
		error := APIParameterErrorParameterErrorSimple(validationErrorCode, defaultEnglishMessage, b.parameter)
		b.DataValidationErrors = append(b.DataValidationErrors, error)
	}
	return b
}

func (b *DataValidatorBuilder) ListNotEmpty() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	list, ok := b.value.([]interface{})
	if !ok {
		validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".is.not.list"
		defaultEnglishMessage := "The parameter `" + b.parameter + "` should be a list."
		error := APIParameterErrorParameterErrorSimple(validationErrorCode, defaultEnglishMessage, b.parameter)
		b.DataValidationErrors = append(b.DataValidationErrors, error)
		return b
	}
	if len(list) == 0 {
		validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".cannot.be.empty"
		defaultEnglishMessage := "The parameter `" + b.parameter + "` cannot be empty. You must select at least one."
		error := APIParameterErrorParameterErrorSimple(validationErrorCode, defaultEnglishMessage, b.parameter)
		b.DataValidationErrors = append(b.DataValidationErrors, error)
	}
	return b
}

func (b *DataValidatorBuilder) AnyOfNotNull(object ...interface{}) *DataValidatorBuilder {
	hasData := false
	for _, obj := range object {
		if obj != nil {
			hasData = true
			break
		}
	}
	if !hasData {
		validationErrorCode := "validation.msg." + b.resource + ".no.parameters.for.update"
		error := APIParameterErrorParameterErrorSimple(validationErrorCode, "No parameters passed for update.", "id")
		b.DataValidationErrors = append(b.DataValidationErrors, error)
	}
	return b
}

func (b *DataValidatorBuilder) InValidValue(parameterValueCode string, invalidValue interface{}) *DataValidatorBuilder {
	validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".invalid." + parameterValueCode
	defaultEnglishMessage := "The parameter `" + b.parameter + "` has an invalid value."
	error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, invalidValue)
	b.DataValidationErrors = append(b.DataValidationErrors, error)
	return b
}

func (b *DataValidatorBuilder) MustBeBlankWhenParameterProvided(parameterName string, parameterValue interface{}) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value == nil && parameterValue != nil {
		return b
	}
	if b.value != nil && strings.TrimSpace(toString(b.value)) == "" && parameterValue != nil && strings.TrimSpace(toString(parameterValue)) != "" {
		return b
	}
	validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".cannot.also.be.provided.when." + parameterName + ".is.populated"
	defaultEnglishMessage := "The parameter `" + b.parameter + "` cannot also be provided when `" + parameterName + "` is populated."
	error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, b.value, parameterName, parameterValue)
	b.DataValidationErrors = append(b.DataValidationErrors, error)
	return b
}

func (b *DataValidatorBuilder) CantBeBlankWhenParameterProvidedIs(parameterName string, parameterValue interface{}) *DataValidatorBuilder {
	if b.value != nil && strings.TrimSpace(toString(b.value)) != "" {
		return b
	}
	validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".must.be.provided.when." + parameterName + ".is." + toString(parameterValue)
	defaultEnglishMessage := "The parameter `" + b.parameter + "` must be provided when `" + parameterName + "` is " + toString(parameterValue)
	error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, b.value, parameterName, parameterValue)
	b.DataValidationErrors = append(b.DataValidationErrors, error)
	return b
}

func (b *DataValidatorBuilder) CompareMinimumAndMaximumAmounts(minimumBalance, maximumBalance *float64) *DataValidatorBuilder {
	if minimumBalance != nil && maximumBalance != nil && *maximumBalance < *minimumBalance {
		validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".is.not.within.expected.range"
		defaultEnglishMessage := "The parameter `" + b.parameter + "` minimum amount " + toString(*minimumBalance) + " should less than the maximum amount " + toString(*maximumBalance) + "."
		error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, *minimumBalance, *maximumBalance)
		b.DataValidationErrors = append(b.DataValidationErrors, error)
		return b
	}
	return b
}

func (b *DataValidatorBuilder) InMinAndMaxAmountRange(minimumAmount, maximumAmount *float64) *DataValidatorBuilder {
	if minimumAmount == nil || maximumAmount == nil || b.value == nil {
		return b
	}
	amount, _ := strconv.ParseFloat(toString(b.value), 64)
	if amount < *minimumAmount || amount > *maximumAmount {
		validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".amount.is.not.within.min.max.range"
		defaultEnglishMessage := "The parameter `" + b.parameter + "` amount " + toString(amount) + " must be between " + toString(*minimumAmount) + " and " + toString(*maximumAmount) + " ."
		error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, amount, *minimumAmount, *maximumAmount)
		b.DataValidationErrors = append(b.DataValidationErrors, error)
		return b
	}
	return b
}

func (b *DataValidatorBuilder) NotLessThanMin(min *float64) *DataValidatorBuilder {
	if min != nil && b.value != nil {
		amount, _ := strconv.ParseFloat(toString(b.value), 64)
		if amount < *min {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".is.less.than.min"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` value " + toString(amount) + " must not be less than the minimum value " + toString(*min)
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, amount, *min)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
			return b
		}
	}
	return b
}

func (b *DataValidatorBuilder) NotGreaterThanMax(max *float64) *DataValidatorBuilder {
	if max != nil && b.value != nil {
		amount, _ := strconv.ParseFloat(toString(b.value), 64)
		if amount > *max {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".is.greater.than.max"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` value " + toString(amount) + " must not be more than maximum value " + toString(*max)
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, amount, *max)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
			return b
		}
	}
	return b
}

func (b *DataValidatorBuilder) NotLessThanMinInt(min *int) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil && min != nil {
		number, _ := strconv.Atoi(toString(b.value))
		if number < *min {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".is.less.than.min"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be greater than the minimum value " + strconv.Itoa(*min)
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, number, *min)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) NotGreaterThanMaxInt(max *int) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil && max != nil {
		number, _ := strconv.Atoi(toString(b.value))
		if number > *max {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".is.greater.than.max"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be less than the maximum value " + strconv.Itoa(*max)
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, number, *max)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) MatchesRegularExpression(expression string) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		matched, _ := regexp.MatchString(expression, toString(b.value))
		if !matched {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".does.not.match.regexp"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must match the provided regular expression [ " + expression + " ] " + "."
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, b.value, expression)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) MatchesRegularExpressionWithMessage(expression, message string) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil {
		matched, _ := regexp.MatchString(expression, toString(b.value))
		if !matched {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".does.not.match.regexp"
			error := APIParameterErrorParameterError(validationErrorCode, message, b.parameter, b.value, expression)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) validateStringFor(validInputs string) *DataValidatorBuilder {
	if b.value == nil {
		if !b.ignoreNullValue && !b.isMandatoryErrorReported() {
			b.NotNull()
		}
		return b
	}
	inputs := strings.Split(validInputs, validInputSeparator)
	validationErr := true
	for _, input := range inputs {
		if strings.EqualFold(input, strings.TrimSpace(toString(b.value))) {
			validationErr = false
			break
		}
	}
	if validationErr {
		validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".value.should.true.or.false"
		defaultEnglishMessage := "The parameter `" + b.parameter + "` value should true or false "
		error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, b.value)
		b.DataValidationErrors = append(b.DataValidationErrors, error)
	}
	return b
}

func (b *DataValidatorBuilder) isMandatoryErrorReported() bool {
	code := b.mandatoryErrorCode()
	parameterName := b.mandatoryParameterName()
	for _, error := range b.DataValidationErrors {
		if error.UserMessageGlobalisationCode == code && error.ParameterName == parameterName {
			return true
		}
	}
	return false
}

func (b *DataValidatorBuilder) ValidateForBooleanValue() *DataValidatorBuilder {
	return b.validateStringFor("TRUE" + validInputSeparator + "FALSE")
}

func (b *DataValidatorBuilder) ValidatePhoneNumber() *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	regex := `^\+?[0-9. ()-]{0,25}$`
	pattern := regexp.MustCompile(regex)
	validationErr := !pattern.MatchString(toString(b.value))
	if validationErr {
		validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".format.is.invalid"
		defaultEnglishMessage := "The parameter `" + b.parameter + "` is in invalid format, should contain '-','+','()' and numbers only."
		error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, b.value)
		b.DataValidationErrors = append(b.DataValidationErrors, error)
	}
	return b
}

func (b *DataValidatorBuilder) ValidateCronExpression() *DataValidatorBuilder {
	if b.value != nil {
		// Go has no Quartz CronExpression; use a cron library (e.g.
		// github.com/robfig/cron/v3) for cron validation.
		_ = toString(b.value)
	}
	return b
}

func (b *DataValidatorBuilder) ValidateDateAfter(date *time.Time) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil && date != nil {
		dateVal := b.value.(time.Time)
		if coredomain.IsAfter(date, &dateVal) {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".is.less.than.date"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be greater than the provided date " + date.Format("2006-01-02")
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, dateVal, date)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) ValidateDateBefore(date *time.Time) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil && date != nil {
		dateVal := b.value.(time.Time)
		if coredomain.IsBefore(date, &dateVal) {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".is.greater.than.date"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be less than the provided date" + date.Format("2006-01-02")
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, dateVal, date)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) ValidateDateAfterOrEqual(date *time.Time) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil && date != nil {
		dateVal := b.value.(time.Time)
		if coredomain.IsBefore(&dateVal, date) {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".is.before.than.date"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be greater than or equal to the provided date: " + date.Format("2006-01-02")
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, dateVal, date)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) ValidateDateBeforeOrEqual(date *time.Time) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil && date != nil {
		dateVal := b.value.(time.Time)
		if coredomain.IsAfter(&dateVal, date) {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".is.greater.than.date"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be less than or equal to the provided date: " + date.Format("2006-01-02")
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, dateVal, date)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) ValidateDateForEqual(date *time.Time) *DataValidatorBuilder {
	if b.value == nil && b.ignoreNullValue {
		return b
	}
	if b.value != nil && date != nil {
		dateVal := b.value.(time.Time)
		if !coredomain.IsEqual(dateVal, *date) {
			validationErrorCode := "validation.msg." + b.resource + "." + b.parameter + ".is.not.equal.to.date"
			defaultEnglishMessage := "The parameter `" + b.parameter + "` must be equal to the provided date" + date.Format("2006-01-02")
			error := APIParameterErrorParameterError(validationErrorCode, defaultEnglishMessage, b.parameter, dateVal, date)
			b.DataValidationErrors = append(b.DataValidationErrors, error)
		}
	}
	return b
}

func (b *DataValidatorBuilder) ThrowValidationErrors() error {
	if len(b.DataValidationErrors) > 0 {
		return newPlatformAPIDataValidationException("validation.msg.validation.errors.exist", "Validation errors exist.", b.DataValidationErrors)
	}
	return nil
}

// BuildValidationParameterAPIError builds a validation parameter API error.
func BuildValidationParameterAPIError(resource, parameterName, errorCode, errorMessage string, defaultUserMessageArgs ...interface{}) *APIParameterError {
	validationErrorCode := "validation.msg." + resource + "." + parameterName + errorCode
	defaultEnglishMessage := "The parameter `" + parameterName + "` " + errorMessage
	return APIParameterErrorParameterErrorSimple(validationErrorCode, defaultEnglishMessage, parameterName, defaultUserMessageArgs...)
}

func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch s := v.(type) {
	case string:
		return s
	case int:
		return strconv.Itoa(s)
	case int64:
		return strconv.FormatInt(s, 10)
	case float64:
		return strconv.FormatFloat(s, 'f', -1, 64)
	default:
		return ""
	}
}

func (b *DataValidatorBuilder) JSONArrayNotEmpty() *DataValidatorBuilder { return b }
