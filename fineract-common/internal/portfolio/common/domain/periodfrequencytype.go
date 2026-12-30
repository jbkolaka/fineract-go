package domain

type PeriodFrequencyType int

const (
	PeriodFrequencyDays        PeriodFrequencyType = 0
	PeriodFrequencyWeeks       PeriodFrequencyType = 1
	PeriodFrequencyMonths      PeriodFrequencyType = 2
	PeriodFrequencyYears       PeriodFrequencyType = 3
	PeriodFrequencyWholeTerm   PeriodFrequencyType = 4
	PeriodFrequencyInvalid     PeriodFrequencyType = 5
	PeriodFrequencySemiMonthly PeriodFrequencyType = 6
)

func PeriodFrequencyTypeFromInt(value int) PeriodFrequencyType {
	switch value {
	case 0, 1, 2, 3, 4, 6:
		return PeriodFrequencyType(value)
	default:
		return PeriodFrequencyInvalid
	}
}

func (t PeriodFrequencyType) Value() int { return int(t) }

func (t PeriodFrequencyType) Code() string {
	switch t {
	case PeriodFrequencyDays:
		return "periodFrequencyType.days"
	case PeriodFrequencyWeeks:
		return "periodFrequencyType.weeks"
	case PeriodFrequencyMonths:
		return "periodFrequencyType.months"
	case PeriodFrequencyYears:
		return "periodFrequencyType.years"
	case PeriodFrequencyWholeTerm:
		return "periodFrequencyType.whole_term"
	case PeriodFrequencySemiMonthly:
		return "periodFrequencyType.semiMonthly"
	default:
		return "periodFrequencyType.invalid"
	}
}

func (t PeriodFrequencyType) IsMonthly() bool     { return t == PeriodFrequencyMonths }
func (t PeriodFrequencyType) IsYearly() bool      { return t == PeriodFrequencyYears }
func (t PeriodFrequencyType) IsWeekly() bool      { return t == PeriodFrequencyWeeks }
func (t PeriodFrequencyType) IsDaily() bool       { return t == PeriodFrequencyDays }
func (t PeriodFrequencyType) IsSemiMonthly() bool { return t == PeriodFrequencySemiMonthly }

func PeriodFrequencyTypeIntegerValues() []int {
	return []int{int(PeriodFrequencyDays), int(PeriodFrequencyWeeks), int(PeriodFrequencyMonths),
		int(PeriodFrequencyYears), int(PeriodFrequencyWholeTerm)}
}
