package api

import (
	"strings"

	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// IDType represents the type of an identifier (id, external id, short name).
type IDType struct {
	name string
}

var (
	IDTypeID         = IDType{name: "ID"}
	IDTypeExternalID = IDType{name: "EXTERNAL_ID"}
	IDTypeShortName  = IDType{name: "SHORT_NAME"}
)

var allIDTypes = []IDType{
	IDTypeID,
	IDTypeExternalID,
	IDTypeShortName,
}

func (t IDType) Name() string {
	return t.name
}

func (t IDType) String() string {
	return t.name
}

// IsDefault reports whether this ID type is the default option.
func (t IDType) IsDefault() bool {
	return t == IDTypeID
}

// ResolveDefault returns the default ID type.
func ResolveDefaultIDType() IDType {
	return IDTypeID
}

// ResolveIDType resolves the given id type string to an IDType.
func ResolveIDType(idType string) (IDType, error) {
	return resolveIDTypeFromValues(allIDTypes, idType)
}

func resolveIDTypeFromValues(values []IDType, idType string) (IDType, error) {
	if idType == "" {
		return defaultIDTypeOption(values), nil
	}
	formatted := FormatIDType(idType)
	for _, v := range values {
		if v.name == formatted {
			return v, nil
		}
	}
	return IDType{}, resolveFailed(formatted, nil)
}

// FormatIDType formats the id type by replacing dashes with underscores and
// upper-casing.
func FormatIDType(idType string) string {
	return strings.ToUpper(strings.ReplaceAll(idType, "-", "_"))
}

func resolveFailed(idType string, e error) error {
	return coreexception.NewPlatformAPIDataValidationExceptionWithParams(
		"error.msg.id.type.not.found",
		"Provided type "+idType+" is not supported",
		"idType", e, idType,
	)
}

func defaultIDTypeOption(values []IDType) IDType {
	for _, v := range values {
		if v.IsDefault() {
			return v
		}
	}
	return IDType{}
}
