package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/portfolio/common/domain"
)

const (
	DaysInMonthTypeName = "daysInMonthType"
	DaysInYearTypeName  = "daysInYearType"
)

func BasicPeriodFrequencyTypes() []domain.PeriodFrequencyType {
	return []domain.PeriodFrequencyType{
		domain.PeriodFrequencyDays, domain.PeriodFrequencyWeeks,
		domain.PeriodFrequencyMonths, domain.PeriodFrequencyYears,
	}
}

func CommonEnumeration(typeName string, id int) *core.EnumOptionData {
	switch typeName {
	case DaysInMonthTypeName:
		option := DaysInMonthType(domain.DaysInMonthTypeFromInt(id))
		return &option
	case DaysInYearTypeName:
		option := DaysInYearType(domain.DaysInYearTypeFromInt(id))
		return &option
	default:
		return nil
	}
}

func TermFrequencyTypeFromInt(id int, codePrefix string) core.EnumOptionData {
	return TermFrequencyType(domain.PeriodFrequencyTypeFromInt(id), codePrefix)
}

func TermFrequencyType(value domain.PeriodFrequencyType, codePrefix string) core.EnumOptionData {
	labels := map[domain.PeriodFrequencyType]string{
		domain.PeriodFrequencyDays: "Days", domain.PeriodFrequencyWeeks: "Weeks",
		domain.PeriodFrequencyMonths: "Months", domain.PeriodFrequencyYears: "Years",
		domain.PeriodFrequencySemiMonthly: "Semi Monthly",
	}
	label, ok := labels[value]
	if !ok {
		value = domain.PeriodFrequencyInvalid
		label = "Invalid"
		codePrefix = ""
	}
	return enumOption(value.Value(), codePrefix+value.Code(), label)
}

func ConditionTypeFromInt(id int, codePrefix string) core.EnumOptionData {
	return ConditionType(domain.ConditionTypeFromInt(id), codePrefix)
}

func ConditionType(value domain.ConditionType, codePrefix string) core.EnumOptionData {
	labels := map[domain.ConditionType]string{
		domain.ConditionEqual: "equal", domain.ConditionNotEqual: "notEqual",
		domain.ConditionGreaterThan: "greaterthan", domain.ConditionLessThan: "lessthan",
	}
	label, ok := labels[value]
	if !ok {
		value = domain.ConditionInvalid
		label = "Invalid"
		codePrefix = ""
	}
	return enumOption(value.Value(), codePrefix+value.Code(), label)
}

func ConditionTypeOptions(values []domain.ConditionType, codePrefix string) []core.EnumOptionData {
	options := make([]core.EnumOptionData, 0, len(values))
	for _, value := range values {
		if value != domain.ConditionInvalid {
			options = append(options, ConditionType(value, codePrefix))
		}
	}
	return options
}

func DaysInMonthTypeFromInt(id int) core.EnumOptionData {
	return DaysInMonthType(domain.DaysInMonthTypeFromInt(id))
}

func DaysInMonthType(value domain.DaysInMonthType) core.EnumOptionData {
	label := "Invalid"
	switch value {
	case domain.DaysInMonthActual:
		label = "Actual"
	case domain.DaysInMonth30:
		label = "30 Days"
	default:
		value = domain.DaysInMonthInvalid
	}
	return enumOption(value.Value(), value.Code(), label)
}

func DaysInYearTypeFromInt(id int) core.EnumOptionData {
	return DaysInYearType(domain.DaysInYearTypeFromInt(id))
}

func DaysInYearType(value domain.DaysInYearType) core.EnumOptionData {
	labels := map[domain.DaysInYearType]string{
		domain.DaysInYearActual: "Actual", domain.DaysInYear360: "360 Days",
		domain.DaysInYear364: "364 Days", domain.DaysInYear365: "365 Days",
	}
	label, ok := labels[value]
	if !ok {
		value = domain.DaysInYearInvalid
		label = "Invalid"
	}
	return enumOption(value.Value(), value.Code(), label)
}

func enumOption(id int, code, label string) core.EnumOptionData {
	return core.EnumOptionData{ID: int64(id), Code: code, Value: label}
}
