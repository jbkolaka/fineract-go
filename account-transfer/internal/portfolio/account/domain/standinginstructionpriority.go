package domain

// StandingInstructionPriority mirrors the Java enum.
type StandingInstructionPriority int

const (
	StandingInstructionPriorityInvalid StandingInstructionPriority = 0
	StandingInstructionPriorityUrgent  StandingInstructionPriority = 1
	StandingInstructionPriorityHigh    StandingInstructionPriority = 2
	StandingInstructionPriorityMedium  StandingInstructionPriority = 3
	StandingInstructionPriorityLow     StandingInstructionPriority = 4
)

func (s StandingInstructionPriority) Value() int { return int(s) }

func (s StandingInstructionPriority) Code() string {
	switch s {
	case StandingInstructionPriorityUrgent:
		return "standingInstructionPriority.urgent"
	case StandingInstructionPriorityHigh:
		return "standingInstructionPriority.high"
	case StandingInstructionPriorityMedium:
		return "standingInstructionPriority.medium"
	case StandingInstructionPriorityLow:
		return "standingInstructionPriority.low"
	default:
		return "standingInstructionPriority.invalid"
	}
}

func StandingInstructionPriorityFromInt(v int) StandingInstructionPriority {
	switch v {
	case 1:
		return StandingInstructionPriorityUrgent
	case 2:
		return StandingInstructionPriorityHigh
	case 3:
		return StandingInstructionPriorityMedium
	case 4:
		return StandingInstructionPriorityLow
	default:
		return StandingInstructionPriorityInvalid
	}
}

func (s StandingInstructionPriority) IsHighPriority() bool {
	return s == StandingInstructionPriorityHigh
}
func (s StandingInstructionPriority) IsLowPriority() bool { return s == StandingInstructionPriorityLow }
func (s StandingInstructionPriority) IsUrgentPriority() bool {
	return s == StandingInstructionPriorityUrgent
}
func (s StandingInstructionPriority) IsMediumPriority() bool {
	return s == StandingInstructionPriorityMedium
}
