package request

// AccountTransferRequest mirrors the Java DTO.
type AccountTransferRequest struct {
	TransferDescription string `json:"transferDescription,omitempty"`
	ToOfficeID          string `json:"toOfficeId,omitempty"`
	ToAccountType       string `json:"toAccountType,omitempty"`
	DateFormat          string `json:"dateFormat,omitempty"`
	TransferAmount      string `json:"transferAmount,omitempty"`
	ToAccountID         string `json:"toAccountId,omitempty"`
	FromClientID        string `json:"fromClientId,omitempty"`
	Locale              string `json:"locale,omitempty"`
	TransferDate        string `json:"transferDate,omitempty"`
	TransferTime        string `json:"transferTime,omitempty"`
	FromAccountType     string `json:"fromAccountType,omitempty"`
	ToClientID          string `json:"toClientId,omitempty"`
	FromAccountID       string `json:"fromAccountId,omitempty"`
	FromOfficeID        string `json:"fromOfficeId,omitempty"`
	PaymentTypeID       *int64 `json:"paymentTypeId,omitempty"`
	AccountNumber       string `json:"accountNumber,omitempty"`
	CheckNumber         string `json:"checkNumber,omitempty"`
	RoutingCode         string `json:"routingCode,omitempty"`
	ReceiptNumber       string `json:"receiptNumber,omitempty"`
	BankNumber          string `json:"bankNumber,omitempty"`
}
