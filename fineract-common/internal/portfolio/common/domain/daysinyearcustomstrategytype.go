package domain

type DaysInYearCustomStrategyType string

const (
	FullLeapYear    DaysInYearCustomStrategyType = "DaysInYearCustomStrategyType.fullLeapYear"
	Feb29PeriodOnly DaysInYearCustomStrategyType = "DaysInYearCustomStrategyType.feb29PeriodOnly"
)

func (t DaysInYearCustomStrategyType) Code() string { return string(t) }

func (t DaysInYearCustomStrategyType) HumanReadableName() string {
	switch t {
	case FullLeapYear:
		return "Full Leap Year"
	case Feb29PeriodOnly:
		return "Feb 29 Period Only"
	default:
		return ""
	}
}

func ParseDaysInYearCustomStrategyType(code string) (DaysInYearCustomStrategyType, bool) {
	value := DaysInYearCustomStrategyType(code)
	switch value {
	case FullLeapYear, Feb29PeriodOnly:
		return value, true
	default:
		return "", false
	}
}
