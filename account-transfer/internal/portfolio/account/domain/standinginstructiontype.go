package domain

// StandingInstructionType mirrors the Java enum.
type StandingInstructionType int

const (
	StandingInstructionTypeInvalid StandingInstructionType = 0
	StandingInstructionTypeFixed   StandingInstructionType = 1
	StandingInstructionTypeDues    StandingInstructionType = 2
)

func (s StandingInstructionType) Value() int { return int(s) }

func (s StandingInstructionType) Code() string {
	switch s {
	case StandingInstructionTypeFixed:
		return "standingInstructionType.fixed"
	case StandingInstructionTypeDues:
		return "standingInstructionType.dues"
	default:
		return "standingInstructionType.invalid"
	}
}

func StandingInstructionTypeFromInt(v int) StandingInstructionType {
	switch v {
	case 1:
		return StandingInstructionTypeFixed
	case 2:
		return StandingInstructionTypeDues
	default:
		return StandingInstructionTypeInvalid
	}
}

func (s StandingInstructionType) IsFixedAmoutTransfer() bool {
	return s == StandingInstructionTypeFixed
}
func (s StandingInstructionType) IsDuesAmoutTransfer() bool { return s == StandingInstructionTypeDues }
