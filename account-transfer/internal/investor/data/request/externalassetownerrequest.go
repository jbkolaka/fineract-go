package request

// ExternalAssetOwnerRequest is the request body for initiating an external
// asset owner transfer.
type ExternalAssetOwnerRequest struct {
	SettlementDate          string `json:"settlementDate"`
	OwnerExternalID         string `json:"ownerExternalId"`
	TransferExternalID      string `json:"transferExternalId"`
	TransferExternalGroupID string `json:"transferExternalGroupId"`
	PurchasePriceRatio      string `json:"purchasePriceRatio"`
	DateFormat              string `json:"dateFormat"`
	Locale                  string `json:"locale"`
}
