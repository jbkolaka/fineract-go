package condition

import (
	"reflect"

	finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
)

// SpringPropertiesFactory binds configuration properties. In Java this uses
// Spring's Binder and the @ConfigurationProperties annotation; in Go, config
// properties are typically loaded by your config library (e.g. viper, envconfig)
// — this is the Go equivalent helper for binding a property prefix to a struct.
type SpringPropertiesFactory struct{}

// GetFromEnvironment binds the configuration properties class (via its
// @ConfigurationProperties prefix/value) from the environment.
func GetFromEnvironment[T any](environment finconfig.Environment, prefix string) (*T, error) {
	value := environment.Bind(prefix, reflect.TypeOf((*T)(nil)).Elem())
	if value == nil {
		return nil, nil
	}
	typed, _ := value.(*T)
	return typed, nil
}

// GetFromEnvironmentWithClass binds the configuration properties for the given
// class token.
func GetFromEnvironmentWithClass[T any](environment finconfig.Environment, propertyName string) (*T, error) {
	return GetFromEnvironment[T](environment, propertyName)
}
