package domain

import "time"

type DayOfWeekType int

const (
	Monday DayOfWeekType = iota + 1
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
	DayOfWeekInvalid DayOfWeekType = 0
)

func DayOfWeekTypeFromInt(value int) DayOfWeekType {
	if value < int(Monday) || value > int(Sunday) {
		return DayOfWeekInvalid
	}
	return DayOfWeekType(value)
}

func (t DayOfWeekType) Value() int { return int(t) }

func (t DayOfWeekType) Code() string {
	switch t {
	case Monday:
		return "weekDayType.monday"
	case Tuesday:
		return "weekDayType.tuesday"
	case Wednesday:
		return "weekDayType.wednesday"
	case Thursday:
		return "weekDayType.thursday"
	case Friday:
		return "weekDayType.friday"
	case Saturday:
		return "weekDayType.saturday"
	case Sunday:
		return "weekDayType.sunday"
	default:
		return "weekDayType.invalid"
	}
}

func DayOfWeekTypeFromTime(value time.Weekday) DayOfWeekType {
	if value == time.Sunday {
		return Sunday
	}
	return DayOfWeekType(value + 1)
}
