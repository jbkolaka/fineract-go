package data

// CodeValueData mirrors org.apache.fineract.infrastructure.codes.data.CodeValueData.
type CodeValueData struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Position    int    `json:"position"`
	Active      *bool  `json:"active"`
	Mandatory   *bool  `json:"mandatory"`
}
