package domain

import configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"

// ExternalServicesProperties is the persistent entity for an external service
// property.
type ExternalServicesProperties struct {
	externalServicePropertiesPK *ExternalServicePropertiesPK
	Value                       string
}

func (p *ExternalServicesProperties) SetExternalServicePropertiesPK(pk *ExternalServicePropertiesPK) {
	p.externalServicePropertiesPK = pk
}

func (p *ExternalServicesProperties) ExternalServicePropertiesPK() *ExternalServicePropertiesPK {
	return p.externalServicePropertiesPK
}

func (p *ExternalServicesProperties) UpdateValue(value *string) {
	if value == nil || *value == "" {
		p.Value = ""
		return
	}
	p.Value = *value
}

func (p *ExternalServicesProperties) ToData() *configurationdata.ExternalServicesPropertiesData {
	var name string
	if p.externalServicePropertiesPK != nil {
		name = p.externalServicePropertiesPK.Name
	}
	return &configurationdata.ExternalServicesPropertiesData{
		Name:  name,
		Value: p.Value,
	}
}
