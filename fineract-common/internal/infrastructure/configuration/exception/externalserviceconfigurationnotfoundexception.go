package exception

import (
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// ExternalServiceConfigurationNotFoundException is thrown when an external
// service or one of its properties is not found.
type ExternalServiceConfigurationNotFoundException struct {
	*coreexception.AbstractPlatformResourceNotFoundException
}

func NewExternalServiceConfigurationNotFoundException(externalServiceName, name string) *ExternalServiceConfigurationNotFoundException {
	return &ExternalServiceConfigurationNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.externalservice.property.invalid",
			"Parameter`"+name+"` does not exist for the ServiceName `"+externalServiceName+"`",
			name, externalServiceName,
		),
	}
}

func NewExternalServiceConfigurationNotFoundExceptionByServiceName(serviceName string) *ExternalServiceConfigurationNotFoundException {
	return &ExternalServiceConfigurationNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.externalservice.servicename.invalid",
			"Service Name`"+serviceName+"` does not exist",
			serviceName,
		),
	}
}

func NewExternalServiceConfigurationNotFoundExceptionByExternalServiceNameAndName(externalServiceName, name string) *ExternalServiceConfigurationNotFoundException {
	return &ExternalServiceConfigurationNotFoundException{
		AbstractPlatformResourceNotFoundException: coreexception.NewAbstractPlatformResourceNotFoundException(
			"error.msg.externalservice.property.invalid",
			"Parameter`"+name+"` does not exist for the ServiceName `"+externalServiceName+"`",
			name, externalServiceName,
		),
	}
}
