package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/portfolio/common/domain"
)

type DropdownReadPlatformServiceImpl struct{}

func NewDropdownReadPlatformService() DropdownReadPlatformService {
	return DropdownReadPlatformServiceImpl{}
}

func (DropdownReadPlatformServiceImpl) RetrievePeriodFrequencyTypeOptions() []core.EnumOptionData {
	values := []domain.PeriodFrequencyType{
		domain.PeriodFrequencyDays, domain.PeriodFrequencyWeeks, domain.PeriodFrequencyMonths,
		domain.PeriodFrequencyYears, domain.PeriodFrequencyWholeTerm,
	}
	options := make([]core.EnumOptionData, 0, len(values))
	for _, value := range values {
		options = append(options, TermFrequencyType(value, "frequency"))
	}
	return options
}

func (DropdownReadPlatformServiceImpl) RetrieveConditionTypeOptions() []core.EnumOptionData {
	values := []domain.ConditionType{
		domain.ConditionEqual, domain.ConditionNotEqual, domain.ConditionGreaterThan, domain.ConditionLessThan,
	}
	return ConditionTypeOptions(values, "condition")
}

func (DropdownReadPlatformServiceImpl) RetrieveDaysInMonthTypeOptions() []core.EnumOptionData {
	return []core.EnumOptionData{
		DaysInMonthType(domain.DaysInMonthActual),
		DaysInMonthType(domain.DaysInMonth30),
	}
}

func (DropdownReadPlatformServiceImpl) RetrieveDaysInYearTypeOptions() []core.EnumOptionData {
	return []core.EnumOptionData{
		DaysInYearType(domain.DaysInYearActual),
		DaysInYearType(domain.DaysInYear360),
		DaysInYearType(domain.DaysInYear364),
		DaysInYearType(domain.DaysInYear365),
	}
}
