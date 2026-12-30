package api

type BusinessDateUpdateRequest struct {
	DateFormat string `json:"dateFormat"`
	Type       string `json:"type"`
	Date       string `json:"date"`
	Locale     string `json:"locale"`
}
