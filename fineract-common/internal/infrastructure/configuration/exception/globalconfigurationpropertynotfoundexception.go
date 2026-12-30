package exception

import (
	"strconv"

	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// GlobalConfigurationPropertyNotFoundException is thrown when global
// configuration properties are not found.
type GlobalConfigurationPropertyNotFoundException struct {
	*coreexception.AbstractPlatformResourceNotFoundException
}

func NewGlobalConfigurationPropertyNotFoundExceptionByName(propertyName string) *GlobalConfigurationPropertyNotFoundException {
	return &GlobalConfigurationPropertyNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.configuration.property.invalid",
			"Configuration property `"+propertyName+"` does not exist",
			propertyName,
		),
	}
}

func NewGlobalConfigurationPropertyNotFoundExceptionByID(configID int64) *GlobalConfigurationPropertyNotFoundException {
	return &GlobalConfigurationPropertyNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.configuration.id.invalid",
			"Configuration identifier `"+strconv.FormatInt(configID, 10)+"` does not exist",
			configID,
		),
	}
}
