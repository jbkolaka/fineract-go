package data

// ExternalTransferOwnerData holds an external asset owner reference.
type ExternalTransferOwnerData struct {
	ExternalID string `json:"externalId"`
	ID         *int64 `json:"id"`
}
