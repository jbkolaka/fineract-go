package data

import "time"

// StandingInstructionHistoryData mirrors the Java DTO.
type StandingInstructionHistoryData struct {
	StandingInstructionID *int64
	Name                  string
	FromOffice            any
	FromClient            any
	FromAccountType       any
	FromAccount           any
	ToAccountType         any
	ToAccount             any
	ToOffice              any
	ToClient              any
	Amount                float64
	Status                string
	ExecutionTime         *time.Time
	ErrorLog              string
}
