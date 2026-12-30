package exception

import (
	"strconv"

	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// GlobalConfigurationPropertyCannotBeModfied is thrown when someone attempts to
// modify a configuration that cannot be modified.
//
// Note: the type name preserves the Java typo ("Modfied" instead of "Modified").
type GlobalConfigurationPropertyCannotBeModfied struct {
	*coreexception.AbstractPlatformDomainRuleException
}

func NewGlobalConfigurationPropertyCannotBeModfied(configID int64) *GlobalConfigurationPropertyCannotBeModfied {
	return &GlobalConfigurationPropertyCannotBeModfied{
		AbstractPlatformDomainRuleException: coreexception.NewAbstractPlatformDomainRuleException(
			"error.msg.configuration.id.not.modifiable",
			"Configuration identifier `"+strconv.FormatInt(configID, 10)+"` cannot be modified",
			configID,
		),
	}
}
