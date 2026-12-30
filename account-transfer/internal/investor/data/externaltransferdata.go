package data

import "time"

// ExternalTransferData represents an external asset owner transfer.
type ExternalTransferData struct {
	TransferID              int64                        `json:"transferId"`
	Owner                   *ExternalTransferOwnerData   `json:"owner"`
	PreviousOwner           *ExternalTransferOwnerData   `json:"previousOwner"`
	Loan                    *ExternalTransferLoanData    `json:"loan"`
	Details                 *ExternalTransferDataDetails `json:"details"`
	TransferExternalID      string                       `json:"transferExternalId"`
	TransferExternalGroupID string                       `json:"transferExternalGroupId"`
	PurchasePriceRatio      string                       `json:"purchasePriceRatio"`
	SettlementDate          *time.Time                   `json:"settlementDate"`
	Status                  ExternalTransferStatus       `json:"status"`
	SubStatus               ExternalTransferSubStatus    `json:"subStatus"`
	EffectiveFrom           *time.Time                   `json:"effectiveFrom"`
	EffectiveTo             *time.Time                   `json:"effectiveTo"`
}
