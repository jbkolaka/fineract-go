package domain

type ConditionType int

const (
	ConditionInvalid     ConditionType = 0
	ConditionLessThan    ConditionType = 1
	ConditionEqual       ConditionType = 2
	ConditionGreaterThan ConditionType = 3
	ConditionNotEqual    ConditionType = 4
)

func ConditionTypeFromInt(value int) ConditionType {
	switch value {
	case 1:
		return ConditionLessThan
	case 2:
		return ConditionEqual
	case 3:
		return ConditionGreaterThan
	case 4:
		return ConditionNotEqual
	default:
		return ConditionInvalid
	}
}

func (t ConditionType) Value() int { return int(t) }

func (t ConditionType) Code() string {
	switch t {
	case ConditionLessThan:
		return "ConditionType.lessthan"
	case ConditionEqual:
		return "ConditionType.equal"
	case ConditionGreaterThan:
		return "ConditionType.greaterthan"
	case ConditionNotEqual:
		return "ConditionType.notequal"
	default:
		return "ConditionType.invalid"
	}
}

func (t ConditionType) String() string {
	switch t {
	case ConditionLessThan:
		return "LESSTHAN"
	case ConditionEqual:
		return "EQUAL"
	case ConditionGreaterThan:
		return "GREATERTHAN"
	case ConditionNotEqual:
		return "NOT EQUAL"
	default:
		return "INVALID"
	}
}

func ConditionTypeIntegerValues() []int {
	return []int{int(ConditionLessThan), int(ConditionEqual), int(ConditionGreaterThan), int(ConditionNotEqual)}
}
