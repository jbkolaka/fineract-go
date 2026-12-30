package core

import "strings"

// ExternalId mirrors org.apache.fineract.infrastructure.core.domain.ExternalId.
type ExternalId struct {
	Value string
}

func ProduceExternalID(value string) ExternalId {
	return ExternalId{Value: strings.TrimSpace(value)}
}

func (e ExternalId) IsEmpty() bool {
	return strings.TrimSpace(e.Value) == ""
}

func (e ExternalId) GetValue() string {
	return e.Value
}

func (e ExternalId) String() string {
	return e.Value
}

// ThrowExceptionIfEmpty mirrors ExternalId.throwExceptionIfEmpty().
func (e ExternalId) ThrowExceptionIfEmpty() error {
	if e.IsEmpty() {
		return &PlatformApiDataValidationException{
			Errors: []ApiParameterError{
				GeneralError("validation.msg.external.id.is.blank", "External ID cannot be blank."),
			},
		}
	}
	return nil
}
