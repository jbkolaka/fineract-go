package request

// StandingInstructionCreationRequest mirrors the Java DTO.
type StandingInstructionCreationRequest struct {
	FromOfficeID         *int64   `json:"fromOfficeId"`
	FromClientID         *int64   `json:"fromClientId"`
	FromAccountID        *int64   `json:"fromAccountId"`
	FromAccountType      *int     `json:"fromAccountType"`
	ToOfficeID           *int64   `json:"toOfficeId"`
	ToClientID           *int64   `json:"toClientId"`
	ToAccountID          *int64   `json:"toAccountId"`
	ToAccountType        *int     `json:"toAccountType"`
	Name                 string   `json:"name"`
	TransferType         *int     `json:"transferType"`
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
