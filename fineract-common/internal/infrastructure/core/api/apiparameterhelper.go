package api

import (
	"strconv"
	"strings"
)

const genericResultSet = "genericResultSet"

// CommandID extracts the commandId query parameter.
func CommandID(queryParams QueryParams) *int64 {
	value, ok := queryParams.First("commandId")
	if !ok || strings.TrimSpace(value) == "" {
		return nil
	}
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil
	}
	return &id
}

// ExtractFieldsForResponseIfProvided extracts the fields query parameter.
func ExtractFieldsForResponseIfProvided(queryParams QueryParams) map[string]struct{} {
	return extractCommaSeparatedSet(queryParams, "fields")
}

// ExtractAssociationsForResponseIfProvided extracts the associations query
// parameter.
func ExtractAssociationsForResponseIfProvided(queryParams QueryParams) map[string]struct{} {
	return extractCommaSeparatedSet(queryParams, "associations")
}

func extractCommaSeparatedSet(queryParams QueryParams, paramName string) map[string]struct{} {
	fields := make(map[string]struct{})
	value, ok := queryParams.First(paramName)
	if !ok || strings.TrimSpace(value) == "" {
		return fields
	}
	for _, field := range splitCommaSeparated(value) {
		fields[field] = struct{}{}
	}
	return fields
}

func splitCommaSeparated(value string) []string {
	var result []string
	for _, part := range strings.Split(value, ",") {
		result = append(result, strings.TrimSpace(part))
	}
	return result
}

// ExcludeAssociationsForResponseIfProvided removes the given comma-separated
// fields from the fields set.
func ExcludeAssociationsForResponseIfProvided(commaSeparatedParameters string, fields map[string]struct{}) {
	if strings.TrimSpace(commaSeparatedParameters) == "" {
		return
	}
	for _, field := range splitCommaSeparated(commaSeparatedParameters) {
		delete(fields, field)
	}
}

// ExcludeAssociationsForResponseIfProvided removes the "exclude" query
// parameter fields from the fields set.
func ExcludeAssociationsForResponseIfProvidedFromQuery(queryParams QueryParams, fields map[string]struct{}) {
	if value, ok := queryParams.First("exclude"); ok {
		ExcludeAssociationsForResponseIfProvided(value, fields)
	}
}

// ExtractLocale extracts the locale query parameter.
func ExtractLocale(queryParams QueryParams) *Locale {
	if value, ok := queryParams.First("locale"); ok {
		return LocaleFromString(value)
	}
	return nil
}

// ParameterType extracts the parameterType query parameter.
func ParameterType(queryParams QueryParams) bool {
	if value, ok := queryParams.First("parameterType"); ok {
		return strings.EqualFold(value, "true")
	}
	return false
}

// Template extracts the template query parameter.
func Template(queryParams QueryParams) bool {
	if value, ok := queryParams.First("template"); ok {
		return strings.EqualFold(value, "true")
	}
	return false
}

// MakerCheckerable extracts the makerCheckerable query parameter.
func MakerCheckerable(queryParams QueryParams) bool {
	if value, ok := queryParams.First("makerCheckerable"); ok {
		return strings.EqualFold(value, "true")
	}
	return false
}

// IncludeJSON extracts the includeJson query parameter.
func IncludeJSON(queryParams QueryParams) bool {
	if value, ok := queryParams.First("includeJson"); ok {
		return strings.EqualFold(value, "true")
	}
	return false
}

// GenericResultSet extracts the genericResultSet query parameter.
func GenericResultSet(queryParams QueryParams) bool {
	if value, ok := queryParams.First(genericResultSet); ok {
		return strings.EqualFold(value, "true")
	}
	return false
}

// GenericResultSetPassed reports whether the genericResultSet query parameter
// was provided.
func GenericResultSetPassed(queryParams QueryParams) bool {
	_, ok := queryParams.First(genericResultSet)
	return ok
}
