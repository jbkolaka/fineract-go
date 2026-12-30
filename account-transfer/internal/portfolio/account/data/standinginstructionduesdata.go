package data

import "time"

// StandingInstructionDuesData mirrors the Java DTO.
type StandingInstructionDuesData struct {
	DueDate        time.Time
	TotalDueAmount float64
}

func NewStandingInstructionDuesData(dueDate time.Time, totalDueAmount float64) *StandingInstructionDuesData {
	return &StandingInstructionDuesData{DueDate: dueDate, TotalDueAmount: totalDueAmount}
}
