package openapi

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	openapi3 "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/openapi/openapi3"
)

const AlternativeOperationIDExtension = "x-alternative-operation-id"

// EndpointMetadata mirrors JAX-RS class/method metadata (@Path, @Operation, @AlternativeOperationId, @HttpMethod)
type EndpointMetadata struct {
	ResourceName           string
	MethodName             string
	HasPath                bool
	HasHTTPMethod          bool
	OperationID            string
	HasAlternativeOpID     bool
	AlternativeOperationID string
}

type SpecGenerator interface {
	Generate(endpoints []EndpointMetadata) (*openapi3.T, error)
}

type FineractOperationIdReader struct {
	baseReader SpecGenerator
}

func NewFineractOperationIdReader(baseReader SpecGenerator) *FineractOperationIdReader {
	return &FineractOperationIdReader{
		baseReader: baseReader,
	}
}

func (r *FineractOperationIdReader) Read(endpoints []EndpointMetadata) (*openapi3.T, error) {
	if err := validateExplicitOperations(endpoints); err != nil {
		return nil, err
	}

	openAPI, err := r.baseReader.Generate(endpoints)
	if err != nil {
		return nil, err
	}

	if err := validateOperationIDs(openAPI); err != nil {
		return nil, err
	}

	if err := applyAlternativeOperationIDExtension(endpoints, openAPI); err != nil {
		return nil, err
	}

	return openAPI, nil
}

func validateExplicitOperations(endpoints []EndpointMetadata) error {
	operationIDs := make(map[string][]string)

	for _, ep := range endpoints {
		if !ep.HasPath {
			continue
		}

		operationID := trimToNull(ep.OperationID)
		if operationID == nil || !ep.HasHTTPMethod {
			continue
		}

		source := ep.ResourceName + "#" + ep.MethodName
		operationIDs[*operationID] = append(operationIDs[*operationID], source)
	}

	var duplicates []string
	for opID, sources := range operationIDs {
		if len(sources) > 1 {
			duplicates = append(duplicates, fmt.Sprintf("%s -> %s", opID, strings.Join(sources, ", ")))
		}
	}
	sort.Strings(duplicates)

	if len(duplicates) > 0 {
		return fmt.Errorf("duplicate explicit OpenAPI operationIds detected:\n - %s", strings.Join(duplicates, "\n - "))
	}
	return nil
}

func validateOperationIDs(openAPI *openapi3.T) error {
	operationIDs := collectOperationIDs(openAPI)

	var duplicates []string
	for opID, locations := range operationIDs {
		if len(locations) > 1 {
			duplicates = append(duplicates, fmt.Sprintf("%s -> %s", opID, strings.Join(locations, ", ")))
		}
	}
	sort.Strings(duplicates)

	if len(duplicates) > 0 {
		return fmt.Errorf("duplicate OpenAPI operationIds detected:\n - %s", strings.Join(duplicates, "\n - "))
	}
	return nil
}

func collectOperationIDs(openAPI *openapi3.T) map[string][]string {
	operationIDs := make(map[string][]string)
	if openAPI == nil || openAPI.Paths == nil {
		return operationIDs
	}

	for path, pathItem := range openAPI.Paths.Map() {
		for httpMethod, operation := range pathItem.Operations() {
			if operation == nil {
				continue
			}
			operationID := trimToNull(operation.OperationID)
			if operationID != nil {
				operationIDs[*operationID] = append(operationIDs[*operationID], httpMethod+" "+path)
			}
		}
	}
	return operationIDs
}

func applyAlternativeOperationIDExtension(endpoints []EndpointMetadata, openAPI *openapi3.T) error {
	alternativeOperationIDs, err := collectAlternativeOperationIDs(endpoints)
	if err != nil {
		return err
	}

	operationIDs := collectOperationIDs(openAPI)
	if err := validateAlternativeOperationIDTargets(alternativeOperationIDs, operationIDs); err != nil {
		return err
	}

	if len(alternativeOperationIDs) == 0 || openAPI == nil || openAPI.Paths == nil {
		return nil
	}

	for _, pathItem := range openAPI.Paths.Map() {
		for _, operation := range pathItem.Operations() {
			if operation == nil {
				continue
			}
			if altID, ok := alternativeOperationIDs[operation.OperationID]; ok {
				if operation.Extensions == nil {
					operation.Extensions = make(map[string]any)
				}
				operation.Extensions[AlternativeOperationIDExtension] = altID
			}
		}
	}
	return nil
}

func collectAlternativeOperationIDs(endpoints []EndpointMetadata) (map[string]string, error) {
	alternativeOperationIDs := make(map[string]string)
	duplicateAlternativeOperationIDs := make(map[string][]string)

	for _, ep := range endpoints {
		if !ep.HasPath || !ep.HasAlternativeOpID {
			continue
		}

		operationID := trimToNull(ep.OperationID)
		source := ep.ResourceName + "#" + ep.MethodName

		if !ep.HasHTTPMethod {
			return nil, fmt.Errorf("@AlternativeOperationId can only be used on JAX-RS resource methods: %s", source)
		}

		value := trimToNull(ep.AlternativeOperationID)
		if value == nil {
			return nil, fmt.Errorf("@AlternativeOperationId value must not be blank: %s", source)
		}
		if !isJavaIdentifier(*value) || isJavaKeyword(*value) {
			return nil, fmt.Errorf("@AlternativeOperationId must be a valid Java method name: %s -> %s", source, *value)
		}

		resolvedOperationID := ep.MethodName
		if operationID != nil {
			resolvedOperationID = *operationID
		}
		if resolvedOperationID == *value {
			continue
		}

		duplicateAlternativeOperationIDs[*value] = append(duplicateAlternativeOperationIDs[*value], source)
		alternativeOperationIDs[resolvedOperationID] = *value
	}

	var duplicates []string
	for altID, sources := range duplicateAlternativeOperationIDs {
		if len(sources) > 1 {
			duplicates = append(duplicates, fmt.Sprintf("%s -> %s", altID, strings.Join(sources, ", ")))
		}
	}
	sort.Strings(duplicates)

	if len(duplicates) > 0 {
		return nil, fmt.Errorf("duplicate explicit OpenAPI alternativeOperationIds detected:\n - %s", strings.Join(duplicates, "\n - "))
	}
	return alternativeOperationIDs, nil
}

func validateAlternativeOperationIDTargets(alternativeOperationIDs map[string]string, operationIds map[string][]string) error {
	var missing []string
	for operationID := range alternativeOperationIDs {
		if _, exists := operationIds[operationID]; !exists {
			missing = append(missing, operationID)
		}
	}
	sort.Strings(missing)

	if len(missing) > 0 {
		return fmt.Errorf("OpenAPI alternativeOperationIds could not be matched to operationIds:\n - %s", strings.Join(missing, "\n - "))
	}
	return nil
}

func trimToNull(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// isJavaIdentifier mirrors javax.lang.model.SourceVersion.isIdentifier
func isJavaIdentifier(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if i == 0 {
			if !unicode.IsLetter(r) && r != '$' && r != '_' {
				return false
			}
		} else {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '$' && r != '_' {
				return false
			}
		}
	}
	return true
}

var javaKeywords = map[string]struct{}{
	"abstract": {}, "assert": {}, "boolean": {}, "break": {}, "byte": {},
	"case": {}, "catch": {}, "char": {}, "class": {}, "const": {},
	"continue": {}, "default": {}, "do": {}, "double": {}, "else": {},
	"enum": {}, "extends": {}, "false": {}, "final": {}, "finally": {},
	"float": {}, "for": {}, "goto": {}, "if": {}, "implements": {},
	"import": {}, "instanceof": {}, "int": {}, "interface": {}, "long": {},
	"native": {}, "new": {}, "null": {}, "package": {}, "private": {},
	"protected": {}, "public": {}, "return": {}, "short": {}, "static": {},
	"strictfp": {}, "super": {}, "switch": {}, "synchronized": {}, "this": {},
	"throw": {}, "throws": {}, "transient": {}, "true": {}, "try": {},
	"void": {}, "volatile": {}, "while": {}, "_": {},
}

// isJavaKeyword mirrors javax.lang.model.SourceVersion.isKeyword
func isJavaKeyword(s string) bool {
	_, exists := javaKeywords[s]
	return exists
}
