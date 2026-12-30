package request

// StandingInstructionUpdateRequest mirrors the Java DTO.
type StandingInstructionUpdateRequest struct {
	ID                   *int64   `json:"-"`
	Status               *int     `json:"status"`
	Priority             *int     `json:"priority"`
	InstructionType      *int     `json:"instructionType"`
	RecurrenceType       *int     `json:"recurrenceType"`
	RecurrenceFrequency  *int     `json:"recurrenceFrequency"`
	RecurrenceInterval   *int     `json:"recurrenceInterval"`
	Amount               *float64 `json:"amount"`
	AllowPartialTransfer *bool    `json:"allowPartialTransfer"`
	ValidFrom            string   `json:"validFrom"`
	ValidTill            string   `json:"validTill"`
	RecurrenceOnMonthDay string   `json:"recurrenceOnMonthDay"`
	DateFormat           string   `json:"dateFormat"`
	MonthDayFormat       string   `json:"monthDayFormat"`
	Locale               string   `json:"locale"`
}
