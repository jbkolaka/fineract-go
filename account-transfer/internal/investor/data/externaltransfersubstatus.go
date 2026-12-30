package data

// ExternalTransferSubStatus represents a finer-grained status for an external
// asset owner transfer.
type ExternalTransferSubStatus struct {
	name string
}

var (
	ExternalTransferSubStatusBalanceZero      = ExternalTransferSubStatus{name: "BALANCE_ZERO"}
	ExternalTransferSubStatusBalanceNegative  = ExternalTransferSubStatus{name: "BALANCE_NEGATIVE"}
	ExternalTransferSubStatusSamedayTransfers = ExternalTransferSubStatus{name: "SAMEDAY_TRANSFERS"}
	ExternalTransferSubStatusUserRequested    = ExternalTransferSubStatus{name: "USER_REQUESTED"}
	ExternalTransferSubStatusUnsold           = ExternalTransferSubStatus{name: "UNSOLD"}
)

var allExternalTransferSubStatuses = []ExternalTransferSubStatus{
	ExternalTransferSubStatusBalanceZero,
	ExternalTransferSubStatusBalanceNegative,
	ExternalTransferSubStatusSamedayTransfers,
	ExternalTransferSubStatusUserRequested,
	ExternalTransferSubStatusUnsold,
}

func (s ExternalTransferSubStatus) Name() string {
	return s.name
}

func (s ExternalTransferSubStatus) String() string {
	return s.name
}
