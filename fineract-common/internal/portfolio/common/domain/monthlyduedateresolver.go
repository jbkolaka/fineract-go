package domain

import (
	"fmt"
	"time"
)

type DateUnit uint8

const (
	DateUnitDay DateUnit = iota + 1
	DateUnitWeek
	DateUnitMonth
	DateUnitYear
)

func AdjustDate(date, seedDate time.Time, frequencyType PeriodFrequencyType, strategy *MonthEndDueDateStrategy) time.Time {
	seedDay := seedDate.Day()
	if !frequencyType.IsMonthly() || seedDay <= 28 || date.Day() < 28 {
		return date
	}
	targetLastDay := daysInMonth(date.Year(), date.Month())
	if MonthEndDueDateStrategyRollsForward(strategy) && targetLastDay < seedDay {
		return setDay(date, 1).AddDate(0, 1, 0)
	}
	return setDay(date, min(seedDay, targetLastDay))
}

func Unroll(date, seedDate time.Time, frequencyType PeriodFrequencyType, strategy *MonthEndDueDateStrategy) time.Time {
	if !MonthEndDueDateStrategyRollsForward(strategy) || !frequencyType.IsMonthly() || date.Day() != 1 {
		return date
	}
	endOfPreviousMonth := date.AddDate(0, 0, -1)
	if endOfPreviousMonth.Day() < seedDate.Day() {
		return endOfPreviousMonth
	}
	return date
}

func KeepsAnchorDayAfter(date time.Time) bool { return date.Day() >= 28 }

func PlusMonths(seedDate time.Time, months int, strategy *MonthEndDueDateStrategy) time.Time {
	targetMonth := time.Date(seedDate.Year(), seedDate.Month(), 1, seedDate.Hour(), seedDate.Minute(),
		seedDate.Second(), seedDate.Nanosecond(), seedDate.Location()).AddDate(0, months, 0)
	targetLastDay := daysInMonth(targetMonth.Year(), targetMonth.Month())
	day := min(seedDate.Day(), targetLastDay)
	result := setDay(targetMonth, day)
	if MonthEndDueDateStrategyRollsForward(strategy) && day < seedDate.Day() {
		return setDay(targetMonth, 1).AddDate(0, 1, 0)
	}
	return result
}

func PlusPeriods(date time.Time, periods int, unit DateUnit, strategy *MonthEndDueDateStrategy) (time.Time, error) {
	switch unit {
	case DateUnitDay:
		return date.AddDate(0, 0, periods), nil
	case DateUnitWeek:
		return date.AddDate(0, 0, periods*7), nil
	case DateUnitMonth:
		return PlusMonths(date, periods, strategy), nil
	case DateUnitYear:
		return plusYears(date, periods), nil
	default:
		return time.Time{}, fmt.Errorf("unsupported date unit %d", unit)
	}
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func setDay(date time.Time, day int) time.Time {
	return time.Date(date.Year(), date.Month(), day, date.Hour(), date.Minute(), date.Second(),
		date.Nanosecond(), date.Location())
}

func plusYears(date time.Time, years int) time.Time {
	targetYear := date.Year() + years
	targetDay := min(date.Day(), daysInMonth(targetYear, date.Month()))
	return time.Date(targetYear, date.Month(), targetDay, date.Hour(), date.Minute(), date.Second(),
		date.Nanosecond(), date.Location())
}
