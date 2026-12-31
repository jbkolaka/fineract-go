// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/data/request/StandingInstructionSearchParam.java
package request

// StandingInstructionSearchParam mirrors org.apache.fineract.portfolio.account.data.request.StandingInstructionSearchParam.
type StandingInstructionSearchParam struct {
	AccountTransSearchParam
	TransferType *int `json:"transferType,omitempty"`
}

// NewStandingInstructionSearchParam creates a search parameter struct with the given transfer type.
func NewStandingInstructionSearchParam(transferType *int) *StandingInstructionSearchParam {
	return &StandingInstructionSearchParam{TransferType: transferType}
}
