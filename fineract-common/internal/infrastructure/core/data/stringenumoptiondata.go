package data

// StringEnumOptionData is an immutable data object representing a generic
// enumeration value with a string id.
type StringEnumOptionData struct {
	BaseEnumOptionData[string]
}

func NewStringEnumOptionData(id, code, description string) *StringEnumOptionData {
	return &StringEnumOptionData{
		BaseEnumOptionData: BaseEnumOptionData[string]{
			IDValue:    id,
			CodeValue:  code,
			ValueValue: description,
		},
	}
}
