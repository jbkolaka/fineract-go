package domain

// StandingInstructionHistoryStatus mirrors the Java enum.
type StandingInstructionHistoryStatus string

const (
	StandingInstructionHistoryStatusSuccess StandingInstructionHistoryStatus = "success"
	StandingInstructionHistoryStatusPartial StandingInstructionHistoryStatus = "partial"
	StandingInstructionHistoryStatusFailed  StandingInstructionHistoryStatus = "failed"
)

func (s StandingInstructionHistoryStatus) Value() string { return string(s) }

func (s StandingInstructionHistoryStatus) IsValid() bool {
	switch s {
	case StandingInstructionHistoryStatusSuccess, StandingInstructionHistoryStatusPartial, StandingInstructionHistoryStatusFailed:
		return true
	default:
		return false
	}
}
