package openapi

import (
	openapi3 "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/openapi/openapi3"
)

const DateParamRef = "#/components/schemas/DateParam"

type FineractOpenApiSpecFilter struct{}

func NewFineractOpenApiSpecFilter() *FineractOpenApiSpecFilter {
	return &FineractOpenApiSpecFilter{}
}

func (f *FineractOpenApiSpecFilter) IsRemovingUnreferencedDefinitions() bool {
	return true
}

func (f *FineractOpenApiSpecFilter) FilterParameter(parameter *openapi3.Parameter) *openapi3.Parameter {
	if parameter == nil {
		return nil
	}
	if isDateParam(parameter.Schema) {
		parameter.Schema = openapi3.NewSchemaRef("", openapi3.NewStringSchema())
	}
	return parameter
}

func (f *FineractOpenApiSpecFilter) FilterSchemaProperty(property *openapi3.SchemaRef) *openapi3.SchemaRef {
	if isDateParam(property) {
		return openapi3.NewSchemaRef("", openapi3.NewStringSchema())
	}
	return property
}

func isDateParam(schemaRef *openapi3.SchemaRef) bool {
	return schemaRef != nil && DateParamRef == schemaRef.Ref
}
