package api

type GetStandingInstructionHistoryPageItem struct {
	StandingInstructionID int64                              `json:"standingInstructionId,omitempty" example:"1"`
	Name                  string                             `json:"name,omitempty" example:"ACC Transfer"`
	FromOffice            *StandingInstructionOfficeSummary  `json:"fromOffice,omitempty"`
	FromClient            *StandingInstructionClientSummary  `json:"fromClient,omitempty"`
	FromAccountType       *StandingInstructionEnumOption     `json:"fromAccountType,omitempty"`
	FromAccount           *StandingInstructionAccountSummary `json:"fromAccount,omitempty"`
	ToAccountType         *StandingInstructionEnumOption     `json:"toAccountType,omitempty"`
	ToAccount             *StandingInstructionAccountSummary `json:"toAccount,omitempty"`
	ToOffice              *StandingInstructionOfficeSummary  `json:"toOffice,omitempty"`
	ToClient              *StandingInstructionClientSummary  `json:"toClient,omitempty"`
	Amount                float64                            `json:"amount,omitempty" example:"10"`
	Status                string                             `json:"status,omitempty" example:"success"`
	ExecutionTime         []int                              `json:"executionTime,omitempty" example:"2014,6,30"`
	ErrorLog              string                             `json:"errorLog,omitempty" example:" "`
}

type GetStandingInstructionRunHistoryResponse struct {
	TotalFilteredRecords int                                     `json:"totalFilteredRecords,omitempty" example:"2"`
	PageItems            []GetStandingInstructionHistoryPageItem `json:"pageItems,omitempty"`
}
