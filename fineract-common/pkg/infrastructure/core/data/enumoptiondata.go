package data

// EnumOptionData is an immutable data object representing a generic enumeration
// value with a numeric id.
type EnumOptionData struct {
	BaseEnumOptionData[int64]
}

func NewEnumOptionData(id int64, code, description string) *EnumOptionData {
	return &EnumOptionData{
		BaseEnumOptionData: BaseEnumOptionData[int64]{
			IDValue:    id,
			CodeValue:  code,
			ValueValue: description,
		},
	}
}
