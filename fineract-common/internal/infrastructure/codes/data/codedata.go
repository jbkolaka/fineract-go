package data

// CodeData mirrors org.apache.fineract.infrastructure.codes.data.CodeData.
type CodeData struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	SystemDefined bool   `json:"systemDefined"`
}
