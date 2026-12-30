package service

// TransferEventType represents the type of a client transfer event.
type TransferEventType struct {
	value int
	code  string
}

var (
	TransferEventTypeProposal   = TransferEventType{value: 1, code: "transferEvent.proposal"}
	TransferEventTypeAcceptance = TransferEventType{value: 2, code: "transferEvent.acceptance"}
	TransferEventTypeWithdrawal = TransferEventType{value: 3, code: "transferEvent.withdrawal"}
	TransferEventTypeRejection  = TransferEventType{value: 4, code: "transferEvent.rejection"}
)

func (t TransferEventType) Value() int {
	return t.value
}

func (t TransferEventType) Code() string {
	return t.code
}

func (t TransferEventType) IsAcceptance() bool {
	return t.value == TransferEventTypeAcceptance.value
}

// String returns the code, useful for logging.
func (t TransferEventType) String() string {
	return t.code
}
