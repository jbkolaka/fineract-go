package data

import "time"

// GlobalConfigurationData mirrors
// org.apache.fineract.infrastructure.configuration.data.GlobalConfigurationData.
type GlobalConfigurationData struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Enabled     bool   `json:"enabled"`
	Value       *int64 `json:"value,omitempty"`
	DateValue   *time.Time `json:"dateValue,omitempty"`
	StringValue string `json:"stringValue,omitempty"`
	Description string `json:"description,omitempty"`
	TrapDoor    bool   `json:"trapDoor"`
}

func (d *GlobalConfigurationData) IsEnabled() bool {
	return d != nil && d.Enabled
}

func NewGlobalConfigurationData(properties []*GlobalConfigurationPropertyData) *GlobalConfigurationData {
	return &GlobalConfigurationData{}
}
