package domain

import "time"

type DaysInMonthType int

const (
	DaysInMonthInvalid DaysInMonthType = 0
	DaysInMonthActual  DaysInMonthType = 1
	DaysInMonth30      DaysInMonthType = 30
)

func DaysInMonthTypeFromInt(value int) DaysInMonthType {
	switch value {
	case 1:
		return DaysInMonthActual
	case 30:
		return DaysInMonth30
	default:
		return DaysInMonthInvalid
	}
}

func (t DaysInMonthType) Value() int { return int(t) }

func (t DaysInMonthType) Code() string {
	switch t {
	case DaysInMonthActual:
		return "DaysInMonthType.actual"
	case DaysInMonth30:
		return "DaysInMonthType.days360"
	default:
		return "DaysInMonthType.invalid"
	}
}

func (t DaysInMonthType) IsDaysInMonth30() bool { return t == DaysInMonth30 }

func (t DaysInMonthType) NumberOfDays(referenceDate *time.Time) (int, bool) {
	if referenceDate == nil {
		return 0, false
	}
	if t == DaysInMonthActual {
		return time.Date(referenceDate.Year(), referenceDate.Month()+1, 0, 0, 0, 0, 0, referenceDate.Location()).Day(), true
	}
	return int(t), true
}

func DaysInMonthTypeIntegerValues() []int { return []int{int(DaysInMonthActual), int(DaysInMonth30)} }
