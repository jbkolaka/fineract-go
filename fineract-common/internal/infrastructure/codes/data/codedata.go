package data

// CodeData is an immutable data object representing a code.
type CodeData struct {
	ID            *int64 `json:"id"`
	Name          string `json:"name"`
	SystemDefined bool   `json:"systemDefined"`
}

// Instance creates a CodeData with the given id, name and system-defined flag.
func CodeDataInstance(id *int64, name string, systemDefined bool) *CodeData {
	return &CodeData{
		ID:            id,
		Name:          name,
		SystemDefined: systemDefined,
	}
}
