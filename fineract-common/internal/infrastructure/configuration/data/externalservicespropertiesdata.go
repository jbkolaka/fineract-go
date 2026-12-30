package data

// ExternalServicesPropertiesData mirrors
// org.apache.fineract.infrastructure.configuration.data.ExternalServicesPropertiesData.
type ExternalServicesPropertiesData struct {
	Name  string
	Value string
}

func NewExternalServicesPropertiesData(name, value string) *ExternalServicesPropertiesData {
	return &ExternalServicesPropertiesData{Name: name, Value: value}
}
