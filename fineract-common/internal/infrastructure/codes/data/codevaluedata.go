package data

// CodeValueData is an immutable data object representing code-value data.
type CodeValueData struct {
	ID          *int64  `json:"id"`
	Name        string  `json:"name"`
	Position    *int    `json:"position"`
	Description *string `json:"description"`
	Active      *bool   `json:"active"`
	Mandatory   *bool   `json:"mandatory"`
}

// CodeValueDataInstance creates a CodeValueData with the given id, name,
// description, position, active and mandatory flags.
func CodeValueDataInstance(id *int64, name string, description *string, position *int, isActive, mandatory bool) *CodeValueData {
	return &CodeValueData{
		ID:          id,
		Name:        name,
		Position:    position,
		Description: description,
		Active:      &isActive,
		Mandatory:   &mandatory,
	}
}

// CodeValueDataInstanceBasic creates a CodeValueData with the given id, name,
// description and active flag (position and mandatory default to nil/false).
func CodeValueDataInstanceBasic(id *int64, name string, description *string, isActive bool) *CodeValueData {
	mandatory := false
	return &CodeValueData{
		ID:          id,
		Name:        name,
		Position:    nil,
		Description: description,
		Active:      &isActive,
		Mandatory:   &mandatory,
	}
}

// CodeValueDataInstanceMinimal creates a CodeValueData with only the id and
// name (all other fields nil).
func CodeValueDataInstanceMinimal(id *int64, name string) *CodeValueData {
	return &CodeValueData{
		ID:   id,
		Name: name,
	}
}

// CodeValueDataInstanceWithPosition creates a CodeValueData with the given id,
// name, position, description, active and mandatory flags.
func CodeValueDataInstanceWithPosition(id *int64, name string, position *int, description *string, isActive, mandatory bool) *CodeValueData {
	return &CodeValueData{
		ID:          id,
		Name:        name,
		Position:    position,
		Description: description,
		Active:      &isActive,
		Mandatory:   &mandatory,
	}
}
