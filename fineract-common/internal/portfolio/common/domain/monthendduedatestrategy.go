package domain

type MonthEndDueDateStrategy string

const (
	LastDayOfMonth      MonthEndDueDateStrategy = "MonthEndDueDateStrategy.lastDayOfMonth"
	FirstDayOfNextMonth MonthEndDueDateStrategy = "MonthEndDueDateStrategy.firstDayOfNextMonth"
)

func (s MonthEndDueDateStrategy) Code() string { return string(s) }

func (s MonthEndDueDateStrategy) HumanReadableName() string {
	switch s {
	case LastDayOfMonth:
		return "Last day of month"
	case FirstDayOfNextMonth:
		return "First day of next month"
	default:
		return ""
	}
}

func ParseMonthEndDueDateStrategy(code string) (MonthEndDueDateStrategy, bool) {
	value := MonthEndDueDateStrategy(code)
	switch value {
	case LastDayOfMonth, FirstDayOfNextMonth:
		return value, true
	default:
		return "", false
	}
}

func MonthEndDueDateStrategyRollsForward(strategy *MonthEndDueDateStrategy) bool {
	return strategy != nil && *strategy == FirstDayOfNextMonth
}
