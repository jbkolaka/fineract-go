package domain

// StandingInstructionStatus mirrors the Java enum.
type StandingInstructionStatus int

const (
	StandingInstructionStatusInvalid  StandingInstructionStatus = 0
	StandingInstructionStatusActive   StandingInstructionStatus = 1
	StandingInstructionStatusDisabled StandingInstructionStatus = 2
	StandingInstructionStatusDeleted  StandingInstructionStatus = 3
)

func (s StandingInstructionStatus) Value() int { return int(s) }

func (s StandingInstructionStatus) Code() string {
	switch s {
	case StandingInstructionStatusActive:
		return "standingInstructionStatus.active"
	case StandingInstructionStatusDisabled:
		return "standingInstructionStatus.disabled"
	case StandingInstructionStatusDeleted:
		return "standingInstructionStatus.deleted"
	default:
		return "standingInstructionStatus.invalid"
	}
}

func StandingInstructionStatusFromInt(v int) StandingInstructionStatus {
	switch v {
	case 1:
		return StandingInstructionStatusActive
	case 2:
		return StandingInstructionStatusDisabled
	case 3:
		return StandingInstructionStatusDeleted
	default:
		return StandingInstructionStatusInvalid
	}
}

func (s StandingInstructionStatus) IsActive() bool   { return s == StandingInstructionStatusActive }
func (s StandingInstructionStatus) IsDisabled() bool { return s == StandingInstructionStatusDisabled }
func (s StandingInstructionStatus) IsDeleted() bool  { return s == StandingInstructionStatusDeleted }
