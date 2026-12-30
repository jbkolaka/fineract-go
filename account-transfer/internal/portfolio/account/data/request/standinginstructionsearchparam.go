package request

// StandingInstructionSearchParam mirrors the Java DTO.
type StandingInstructionSearchParam struct {
	AccountTransSearchParam
	TransferType *int `json:"transferType"`
}
