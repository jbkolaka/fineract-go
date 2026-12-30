package domain

// GlobalConfigurationPrimitiveProperty mirrors the persistent
// GlobalConfigurationProperty entity.
type GlobalConfigurationProperty struct {
	ID          int64
	name        string
	enabled     bool
	value       *int64
	description string
	trapDoor    bool
	stringValue *string
}

func NewGlobalConfigurationProperty(id int64, name string, enabled bool, value *int64, description string, trapDoor bool, stringValue *string) *GlobalConfigurationProperty {
	return &GlobalConfigurationProperty{
		ID:          id,
		name:        name,
		enabled:     enabled,
		value:       value,
		description: description,
		trapDoor:    trapDoor,
		stringValue: stringValue,
	}
}

func (p *GlobalConfigurationProperty) Name() string {
	if p == nil {
		return ""
	}
	return p.name
}

func (p *GlobalConfigurationProperty) Value() int64 {
	if p == nil || p.value == nil {
		return 0
	}
	return *p.value
}

func (p *GlobalConfigurationProperty) ValuePtr() *int64 {
	if p == nil {
		return nil
	}
	return p.value
}

func (p *GlobalConfigurationProperty) SetValue(value *int64) {
	if p != nil {
		p.value = value
	}
}

func (p *GlobalConfigurationProperty) IsEnabled() bool {
	return p != nil && p.enabled
}

func (p *GlobalConfigurationProperty) SetEnabled(enabled bool) {
	if p != nil {
		p.enabled = enabled
	}
}

func (p *GlobalConfigurationProperty) StringValue() *string {
	if p == nil {
		return nil
	}
	return p.stringValue
}

func (p *GlobalConfigurationProperty) SetStringValue(value *string) {
	if p != nil {
		p.stringValue = value
	}
}

func (p *GlobalConfigurationProperty) Description() string {
	if p == nil {
		return ""
	}
	return p.description
}

func (p *GlobalConfigurationProperty) IsTrapDoor() bool {
	return p != nil && p.trapDoor
}
