package request

// AccountTransSearchParam mirrors the Java DTO.
type AccountTransSearchParam struct {
	FromOfficeID    *int64 `json:"fromOfficeId"`
	FromClientID    *int64 `json:"fromClientId"`
	FromAccountID   *int64 `json:"fromAccountId"`
	FromAccountType *int   `json:"fromAccountType"`
	ToOfficeID      *int64 `json:"toOfficeId"`
	ToClientID      *int64 `json:"toClientId"`
	ToAccountID     *int64 `json:"toAccountId"`
	ToAccountType   *int   `json:"toAccountType"`
}
