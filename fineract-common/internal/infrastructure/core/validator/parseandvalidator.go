package validator

import (
	"fmt"
	"log/slog"
	"strings"
)

type JsonCommand interface {
	Json() string
}

type FromJsonHelper interface {
	Parse(jsonStr string) (map[string]any, error)
	CheckForUnsupportedParameters(jsonStr string, supportedParameters []string) error
}

type DataValidatorBuilder interface {
	HasError() bool
	GetDataValidationErrors() []any
}

type InvalidJsonError struct{}

func (e *InvalidJsonError) Error() string {
	return "invalid or blank JSON"
}

type PlatformApiDataValidationError struct {
	GlobalisationMessageCode string
	DefaultUserMessage       string
	Errors                   []any
}

func (e *PlatformApiDataValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.GlobalisationMessageCode, e.DefaultUserMessage)
}

type ParseAndValidator struct{}

func NewParseAndValidator() *ParseAndValidator {
	return &ParseAndValidator{}
}

func (v *ParseAndValidator) ExtractJsonObject(jsonHelper FromJsonHelper, command JsonCommand) (map[string]any, error) {
	jsonStr := command.Json()
	if strings.TrimSpace(jsonStr) == "" {
		return nil, &InvalidJsonError{}
	}

	element, err := jsonHelper.Parse(jsonStr)
	if err != nil {
		return nil, err
	}
	return element, nil
}

func (v *ParseAndValidator) ThrowExceptionIfValidationWarningsExist(dataValidator DataValidatorBuilder) error {
	if dataValidator.HasError() {
		errs := dataValidator.GetDataValidationErrors()
		slog.Error("Validation errors", "errors", errs)
		return &PlatformApiDataValidationError{
			GlobalisationMessageCode: "validation.msg.validation.errors.exist",
			DefaultUserMessage:       "Validation errors exist.",
			Errors:                   errs,
		}
	}
	return nil
}

func ValidateRequestBody(jsonStr string) error {
	if strings.TrimSpace(jsonStr) == "" {
		return &InvalidJsonError{}
	}
	return nil
}

func (v *ParseAndValidator) ValidateForSupportedParameters(jsonStr string, supportedParameters []string, fromApiJsonHelper FromJsonHelper) error {
	return fromApiJsonHelper.CheckForUnsupportedParameters(jsonStr, supportedParameters)
}
