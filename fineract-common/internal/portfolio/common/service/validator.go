package service

import (
	"math/big"
	"reflect"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

func ValidateOrThrow(resource string, validate func(*core.DataValidatorBuilder)) error {
	errors := collectValidationErrors(resource, validate)
	if len(errors) == 0 {
		return nil
	}
	return &core.PlatformApiDataValidationException{Errors: errors}
}

func ValidateOrThrowDomainViolation(resource string, validate func(*core.DataValidatorBuilder)) error {
	errors := collectValidationErrors(resource, validate)
	if len(errors) == 0 {
		return nil
	}
	args := make([]any, len(errors))
	for i := range errors {
		args[i] = errors[i]
	}
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "validation.msg.validation.errors.exist",
		DefaultUserMessage:       "Validation errors exist.",
		Args:                     args,
	}
}

func collectValidationErrors(resource string, validate func(*core.DataValidatorBuilder)) []core.ApiParameterError {
	errors := make([]core.ApiParameterError, 0)
	builder := core.NewDataValidatorBuilder(errors).Resource(resource)
	validate(builder)
	return builder.DataValidationErrors
}

func IsChanged(newValue, currentValue any) bool {
	if isNil(newValue) || isNil(currentValue) {
		return isNil(newValue) != isNil(currentValue)
	}
	return !reflect.DeepEqual(newValue, currentValue)
}

func IsBigDecimalChanged(newValue, currentValue *big.Rat) bool {
	if newValue == nil || currentValue == nil {
		return newValue != currentValue
	}
	return newValue.Cmp(currentValue) != 0
}

func isNil(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}
