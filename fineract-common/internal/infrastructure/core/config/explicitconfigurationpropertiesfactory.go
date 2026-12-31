package config

import "reflect"

// ExplicitConfigurationPropertiesFactory binds configuration properties from
// the environment.
type ExplicitConfigurationPropertiesFactory struct{}

// GetProperty binds the property at propertyName to the given type. Returns nil
// if the property cannot be bound (matching the Java orElse(null)).
func GetProperty[T any](environment Environment, propertyName string) *T {
	value := environment.Bind(propertyName, reflect.TypeOf((*T)(nil)).Elem())
	if value == nil {
		return nil
	}
	if typed, ok := value.(*T); ok {
		return typed
	}
	return nil
}
