// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/data/request/StandingInstructionDeleteRequest.java
package request

// StandingInstructionDeleteRequest mirrors org.apache.fineract.portfolio.account.data.request.StandingInstructionDeleteRequest.
type StandingInstructionDeleteRequest struct {
	ID *int64 `json:"-"`
}

// NewStandingInstructionDeleteRequest creates a delete request for the given instruction ID.
func NewStandingInstructionDeleteRequest(id *int64) *StandingInstructionDeleteRequest {
	return &StandingInstructionDeleteRequest{ID: id}
}
