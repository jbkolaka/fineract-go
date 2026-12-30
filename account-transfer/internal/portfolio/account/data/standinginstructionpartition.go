package data

// StandingInstructionPartition mirrors the Java record.
type StandingInstructionPartition struct {
	MinAccountKey    *int64
	MaxAccountKey    *int64
	PageNumber       *int64
	InstructionCount *int64
}
