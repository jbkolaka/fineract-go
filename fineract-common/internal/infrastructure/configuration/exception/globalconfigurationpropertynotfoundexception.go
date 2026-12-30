package exception

import (
	"strconv"

	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// GlobalConfigurationPropertyNotFoundException is thrown when a global
// configuration property cannot be found.
type GlobalConfigurationPropertyNotFoundException struct {
	*coreexception.AbstractPlatformResourceNotFoundException
}

func NewGlobalConfigurationPropertyNotFoundException(id int64) *GlobalConfigurationPropertyNotFoundException {
	return &GlobalConfigurationPropertyNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.global.configuration.property.not.found",
			"Global configuration property with identifier "+strconv.FormatInt(id, 10)+" does not exist",
			id,
		),
	}
}

func NewGlobalConfigurationPropertyNotFoundExceptionByName(name string) *GlobalConfigurationPropertyNotFoundException {
	return &GlobalConfigurationPropertyNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.global.configuration.property.not.found",
			"Global configuration property with name "+name+" does not exist",
			name,
		),
	}
}
