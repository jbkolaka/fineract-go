package data

import "time"

// DueStandingInstruction mirrors the Java record.
type DueStandingInstruction struct {
	Instruction       StandingInstructionData
	TransactionAmount float64
	TransactionDate   time.Time
}
