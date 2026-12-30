package data

import "time"

// GlobalConfigurationPropertyData mirrors
// org.apache.fineract.infrastructure.configuration.data.GlobalConfigurationPropertyData.
type GlobalConfigurationPropertyData struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Enabled     bool   `json:"enabled"`
	Value       *int64 `json:"value,omitempty"`
	DateValue   *time.Time `json:"dateValue,omitempty"`
	StringValue string `json:"stringValue,omitempty"`
	Description string `json:"description,omitempty"`
	TrapDoor    bool   `json:"trapDoor"`
	AllowedValues       []string
	MultipleValuesAllowed bool
}

func NewGlobalConfigurationPropertyData() *GlobalConfigurationPropertyData {
	return &GlobalConfigurationPropertyData{}
}

func (d *GlobalConfigurationPropertyData) SetID(id int64) *GlobalConfigurationPropertyData {
	d.ID = id
	return d
}

func (d *GlobalConfigurationPropertyData) SetName(name string) *GlobalConfigurationPropertyData {
	d.Name = name
	return d
}

func (d *GlobalConfigurationPropertyData) SetEnabled(enabled bool) *GlobalConfigurationPropertyData {
	d.Enabled = enabled
	return d
}

func (d *GlobalConfigurationPropertyData) SetValue(value *int64) *GlobalConfigurationPropertyData {
	d.Value = value
	return d
}

func (d *GlobalConfigurationPropertyData) SetDateValue(dateValue *time.Time) *GlobalConfigurationPropertyData {
	d.DateValue = dateValue
	return d
}

func (d *GlobalConfigurationPropertyData) SetStringValue(value string) *GlobalConfigurationPropertyData {
	d.StringValue = value
	return d
}

func (d *GlobalConfigurationPropertyData) SetDescription(description string) *GlobalConfigurationPropertyData {
	d.Description = description
	return d
}

func (d *GlobalConfigurationPropertyData) SetTrapDoor(trapDoor bool) *GlobalConfigurationPropertyData {
	d.TrapDoor = trapDoor
	return d
}

func (d *GlobalConfigurationPropertyData) IsEnabled() bool {
	return d != nil && d.Enabled
}

func (d *GlobalConfigurationPropertyData) IsTrapDoor() bool {
	return d != nil && d.TrapDoor
}
