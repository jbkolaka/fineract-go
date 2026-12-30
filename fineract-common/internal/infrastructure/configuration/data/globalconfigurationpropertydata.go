package data

// GlobalConfigurationPropertyData mirrors
// org.apache.fineract.infrastructure.configuration.data.GlobalConfigurationPropertyData.
type GlobalConfigurationPropertyData struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Enabled     bool   `json:"enabled"`
	Value       *int64 `json:"value,omitempty"`
	StringValue string `json:"stringValue,omitempty"`
	Description string `json:"description,omitempty"`
	TrapDoor    bool   `json:"trapDoor"`
}

func (d *GlobalConfigurationPropertyData) IsEnabled() bool {
	return d != nil && d.Enabled
}

func (d *GlobalConfigurationPropertyData) IsTrapDoor() bool {
	return d != nil && d.TrapDoor
}
