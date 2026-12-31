package common

// CodeValueData mirrors org.apache.fineract.infrastructure.codes.data.CodeValueData.
type CodeValueData struct {
	ID          *int64  `json:"id,omitempty"`
	Name        string  `json:"name,omitempty"`
	Position    *int    `json:"position,omitempty"`
	Description *string `json:"description,omitempty"`
	Active      *bool   `json:"active,omitempty"`
	Mandatory   *bool   `json:"mandatory,omitempty"`
}

func CodeValueInstance(id int64, name string) *CodeValueData {
	return &CodeValueData{ID: &id, Name: name}
}

// CurrencyData mirrors org.apache.fineract.organisation.monetary.data.CurrencyData.
type CurrencyData struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	DecimalPlaces int    `json:"decimalPlaces"`
	InMultiplesOf *int   `json:"inMultiplesOf,omitempty"`
	DisplaySymbol string `json:"displaySymbol,omitempty"`
	NameCode      string `json:"nameCode,omitempty"`
}

// OfficeData is the dropdown subset of organisation.office.data.OfficeData.
type OfficeData struct {
	ID            *int64 `json:"id,omitempty"`
	Name          string `json:"name,omitempty"`
	NameDecorated string `json:"nameDecorated,omitempty"`
	Hierarchy     string `json:"hierarchy,omitempty"`
	ParentID      *int64 `json:"parentId,omitempty"`
}
