package data

// ExternalTransferStatus represents the status of an external asset owner transfer.
type ExternalTransferStatus struct {
	name string
}

var (
	ExternalTransferStatusActive              = ExternalTransferStatus{name: "ACTIVE"}
	ExternalTransferStatusActiveIntermediate  = ExternalTransferStatus{name: "ACTIVE_INTERMEDIATE"}
	ExternalTransferStatusDeclined            = ExternalTransferStatus{name: "DECLINED"}
	ExternalTransferStatusPending             = ExternalTransferStatus{name: "PENDING"}
	ExternalTransferStatusPendingIntermediate = ExternalTransferStatus{name: "PENDING_INTERMEDIATE"}
	ExternalTransferStatusBuyback             = ExternalTransferStatus{name: "BUYBACK"}
	ExternalTransferStatusBuybackIntermediate = ExternalTransferStatus{name: "BUYBACK_INTERMEDIATE"}
	ExternalTransferStatusCancelled           = ExternalTransferStatus{name: "CANCELLED"}
)

var allExternalTransferStatuses = []ExternalTransferStatus{
	ExternalTransferStatusActive,
	ExternalTransferStatusActiveIntermediate,
	ExternalTransferStatusDeclined,
	ExternalTransferStatusPending,
	ExternalTransferStatusPendingIntermediate,
	ExternalTransferStatusBuyback,
	ExternalTransferStatusBuybackIntermediate,
	ExternalTransferStatusCancelled,
}

func (s ExternalTransferStatus) Name() string {
	return s.name
}

func (s ExternalTransferStatus) String() string {
	return s.name
}
