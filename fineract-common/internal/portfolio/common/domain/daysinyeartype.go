package domain

import "time"

type DaysInYearType int

const (
	DaysInYearInvalid DaysInYearType = 0
	DaysInYearActual  DaysInYearType = 1
	DaysInYear360     DaysInYearType = 360
	DaysInYear364     DaysInYearType = 364
	DaysInYear365     DaysInYearType = 365
)

func DaysInYearTypeFromInt(value int) DaysInYearType {
	switch value {
	case 1:
		return DaysInYearActual
	case 360:
		return DaysInYear360
	case 364:
		return DaysInYear364
	case 365:
		return DaysInYear365
	default:
		return DaysInYearInvalid
	}
}

func (t DaysInYearType) Value() int { return int(t) }

func (t DaysInYearType) Code() string {
	switch t {
	case DaysInYearActual:
		return "DaysInYearType.actual"
	case DaysInYear360:
		return "DaysInYearType.days360"
	case DaysInYear364:
		return "DaysInYearType.days364"
	case DaysInYear365:
		return "DaysInYearType.days365"
	default:
		return "DaysInYearType.invalid"
	}
}

func (t DaysInYearType) IsActual() bool { return t == DaysInYearActual }

func (t DaysInYearType) NumberOfDays(referenceDate *time.Time) (int, bool) {
	if referenceDate == nil {
		return 0, false
	}
	if t == DaysInYearActual {
		return time.Date(referenceDate.Year()+1, time.January, 0, 0, 0, 0, 0, referenceDate.Location()).YearDay(), true
	}
	return int(t), true
}

func DaysInYearTypeIntegerValues() []int {
	return []int{int(DaysInYearActual), int(DaysInYear360), int(DaysInYear364), int(DaysInYear365)}
}
