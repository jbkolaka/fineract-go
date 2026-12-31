package annotation

import "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"

// ApiFacingEnum is implemented by enums that can be returned via the API.
type ApiFacingEnum interface {
	GetCode() string
	GetHumanReadableName() string
	Name() string
}

// GetValuesAsStringEnumOptionDataList returns all enum constants of the type as
// StringEnumOptionData. In Java this uses reflection over the enum class; in Go
// the caller must supply the slice of values.
func GetValuesAsStringEnumOptionDataList[T ApiFacingEnum](values []T) []*data.StringEnumOptionData {
	result := make([]*data.StringEnumOptionData, 0, len(values))
	for _, v := range values {
		result = append(result, data.NewStringEnumOptionData(v.Name(), v.GetCode(), v.GetHumanReadableName()))
	}
	return result
}

// GetStringEnumOptionData returns the StringEnumOptionData for the given enum
// constant name, or nil if the name is nil/blank.
func GetStringEnumOptionData[T ApiFacingEnum](values []T, name string) *data.StringEnumOptionData {
	if name == "" {
		return nil
	}
	for _, v := range values {
		if v.Name() == name {
			return data.NewStringEnumOptionData(v.Name(), v.GetCode(), v.GetHumanReadableName())
		}
	}
	return nil
}

// GetValueAsStringEnumOptionData returns the StringEnumOptionData for this
// enum value.
func GetValueAsStringEnumOptionData(v ApiFacingEnum) *data.StringEnumOptionData {
	return data.NewStringEnumOptionData(v.Name(), v.GetCode(), v.GetHumanReadableName())
}
