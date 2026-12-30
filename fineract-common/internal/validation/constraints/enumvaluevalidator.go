package constraints

import "strings"

type EnumValueValidator struct {
	accepted []string
}

func NewEnumValueValidator(constraint EnumValue) EnumValueValidator {
	return EnumValueValidator{accepted: append([]string(nil), constraint.Values...)}
}

func (v EnumValueValidator) IsValid(value *string) bool {
	if value == nil {
		return false
	}
	for _, accepted := range v.accepted {
		if strings.EqualFold(*value, accepted) {
			return true
		}
	}
	return false
}
