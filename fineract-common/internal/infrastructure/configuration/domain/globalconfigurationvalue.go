package domain

// GlobalConfigurationValue is implemented by enums that enumerate the allowed
// stringValues of a global configuration.
type GlobalConfigurationValue interface {
	// GetValue returns the canonical spelling of the value, as the update API
	// stores it in c_configuration.string_value.
	GetValue() string
}
