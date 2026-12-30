package core

// EnumOptionData mirrors org.apache.fineract.infrastructure.core.data.EnumOptionData.
type EnumOptionData struct {
	ID    int64  `json:"id"`
	Code  string `json:"code"`
	Value string `json:"value"`
}
