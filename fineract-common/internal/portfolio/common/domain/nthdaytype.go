package domain

type NthDayType int

const (
	NthDayInvalid NthDayType = 0
	NthDayOne     NthDayType = 1
	NthDayTwo     NthDayType = 2
	NthDayThree   NthDayType = 3
	NthDayFour    NthDayType = 4
	NthDayFive    NthDayType = 5
	NthDayLast    NthDayType = -1
	NthDayOnDay   NthDayType = -2
)

func NthDayTypeFromInt(value int) NthDayType {
	switch value {
	case 1, 2, 3, 4, 5, -1, -2:
		return NthDayType(value)
	default:
		return NthDayInvalid
	}
}

func (t NthDayType) Value() int { return int(t) }

func (t NthDayType) Code() string {
	switch t {
	case NthDayOne:
		return "nthDayType.one"
	case NthDayTwo:
		return "nthDayType.two"
	case NthDayThree:
		return "nthDayType.three"
	case NthDayFour:
		return "nthDayType.four"
	case NthDayFive:
		return "nthDayType.five"
	case NthDayLast:
		return "nthDayType.last"
	case NthDayOnDay:
		return "nthDayType.onday"
	default:
		return "nthDayType.invalid"
	}
}

func (t NthDayType) IsLastDay() bool { return t == NthDayLast }
func (t NthDayType) IsOnDay() bool   { return t == NthDayOnDay }
