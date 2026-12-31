package coredomain

import (
	"fmt"
	"time"

)

// LocalDateInterval represents an interval between two dates.
type LocalDateInterval struct {
	startDate *time.Time
	endDate   *time.Time
}

func CreateLocalDateInterval(startDate, endDate *time.Time) *LocalDateInterval {
	return &LocalDateInterval{startDate: startDate, endDate: endDate}
}

func (i *LocalDateInterval) StartDate() *time.Time {
	return i.startDate
}

func (i *LocalDateInterval) EndDate() *time.Time {
	return i.endDate
}

func (i *LocalDateInterval) DaysInPeriodInclusiveOfEndDate() int {
	return i.daysBetween() + 1
}

func (i *LocalDateInterval) daysBetween() int {
	return GetExactDifferenceInDays(i.startDate, i.endDate)
}

func (i *LocalDateInterval) ContainsPortionOf(interval *LocalDateInterval) bool {
	return i.ContainsDate(interval.startDate) || i.ContainsDate(interval.endDate)
}

func (i *LocalDateInterval) Contains(interval *LocalDateInterval) bool {
	return i.ContainsDate(interval.startDate) && i.ContainsDate(interval.endDate)
}

func (i *LocalDateInterval) ContainsDate(target *time.Time) bool {
	return i.isBetweenInclusive(i.startDate, i.endDate, target)
}

func (i *LocalDateInterval) isBetweenInclusive(start, end, target *time.Time) bool {
	return !IsBefore(target, start) && !IsAfter(target, end)
}

func (i *LocalDateInterval) FallsBefore(dateToCheck *time.Time) bool {
	return IsBefore(i.endDate, dateToCheck)
}

func (i *LocalDateInterval) String() string {
	return fmt.Sprintf("LocalDateInterval{startDate=%v, endDate=%v}", i.startDate, i.endDate)
}
