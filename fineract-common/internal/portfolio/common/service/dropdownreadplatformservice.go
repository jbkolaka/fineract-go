package service

import "github.com/jbkolaka/fineract-go/fineract-common/core"

type DropdownReadPlatformService interface {
	RetrievePeriodFrequencyTypeOptions() []core.EnumOptionData
	RetrieveConditionTypeOptions() []core.EnumOptionData
	RetrieveDaysInMonthTypeOptions() []core.EnumOptionData
	RetrieveDaysInYearTypeOptions() []core.EnumOptionData
}
