package exception

import (
	"strings"

	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// GlobalConfigurationPropertyValueNotAllowedException is thrown when a
// restricted global configuration without a default holds a stored value that
// is blank or not allowed.
type GlobalConfigurationPropertyValueNotAllowedException struct {
	*coreexception.AbstractPlatformDomainRuleException
}

func NewGlobalConfigurationPropertyValueNotAllowedException(propertyName, storedValue string, allowedValues []string) *GlobalConfigurationPropertyValueNotAllowedException {
	return &GlobalConfigurationPropertyValueNotAllowedException{
		AbstractPlatformDomainRuleException: coreexception.NewAbstractPlatformDomainRuleException(
			"error.msg.configuration.property.value.not.allowed",
			"Configuration property `"+propertyName+"` holds `"+storedValue+"`, which is not one of "+formatStringSlice(allowedValues)+"; correct it through the configurations API",
			propertyName, storedValue, allowedValues,
		),
	}
}

func formatStringSlice(values []string) string {
	return "[" + strings.Join(values, ", ") + "]"
}
