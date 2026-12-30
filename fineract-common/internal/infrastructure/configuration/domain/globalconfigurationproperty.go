package domain

import (
	"time"

	configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"
)

// GlobalConfigurationProperty is the persistent entity for global configuration
// properties.
type GlobalConfigurationProperty struct {
	ID          int64
	Name        string
	Enabled     bool
	Value       *int64
	DateValue   *time.Time
	Description string
	TrapDoor    bool
	StringValue *string
}

func NewGlobalConfigurationProperty(id int64, name string, enabled bool, value *int64, description string, trapDoor bool, stringValue *string) *GlobalConfigurationProperty {
	return &GlobalConfigurationProperty{
		ID:          id,
		Name:        name,
		Enabled:     enabled,
		Value:       value,
		Description: description,
		TrapDoor:    trapDoor,
		StringValue: stringValue,
	}
}

func (p *GlobalConfigurationProperty) IsEnabled() bool {
	return p != nil && p.Enabled
}

func (p *GlobalConfigurationProperty) IsTrapDoor() bool {
	return p != nil && p.TrapDoor
}

func (p *GlobalConfigurationProperty) SetEnabled(enabled bool) {
	if p != nil {
		p.Enabled = enabled
	}
}

func (p *GlobalConfigurationProperty) SetValue(value *int64) {
	if p != nil {
		p.Value = value
	}
}

func (p *GlobalConfigurationProperty) SetStringValue(value *string) {
	if p != nil {
		p.StringValue = value
	}
}

func (p *GlobalConfigurationProperty) SetDateValue(dateValue *time.Time) {
	if p != nil {
		p.DateValue = dateValue
	}
}

// ToData converts the domain entity into its data representation.
func (p *GlobalConfigurationProperty) ToData() *configurationdata.GlobalConfigurationPropertyData {
	if p == nil {
		return nil
	}
	data := &configurationdata.GlobalConfigurationPropertyData{
		ID:          p.ID,
		Name:        p.Name,
		Enabled:     p.Enabled,
		Description: p.Description,
		TrapDoor:    p.TrapDoor,
	}
	if p.Value != nil {
		data.Value = p.Value
	}
	if p.DateValue != nil {
		data.DateValue = p.DateValue
	}
	if p.StringValue != nil {
		data.StringValue = *p.StringValue
	}
	return data
}

// GlobalConfigurationPropertyNewSurveyConfiguration creates a new survey
// configuration property.
func GlobalConfigurationPropertyNewSurveyConfiguration(name string) *GlobalConfigurationProperty {
	return &GlobalConfigurationProperty{
		Name:    name,
		Enabled: true,
		TrapDoor: true,
	}
}
