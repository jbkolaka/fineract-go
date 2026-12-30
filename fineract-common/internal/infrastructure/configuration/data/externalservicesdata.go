package data

// ExternalServicesData represents an external service.
type ExternalServicesData struct {
	ID   *int64 `json:"id"`
	Name string `json:"name"`
}

func NewExternalServicesData(id *int64, name string) *ExternalServicesData {
	return &ExternalServicesData{ID: id, Name: name}
}
