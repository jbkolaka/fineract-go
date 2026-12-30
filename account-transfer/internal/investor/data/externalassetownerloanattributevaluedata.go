package data

// ExternalAssetOwnerLoanAttributeValueData holds a single attribute value
// associated with a loan attribute snapshot.
type ExternalAssetOwnerLoanAttributeValueData struct {
	SnapshotID     int64  `json:"snapshotId"`
	AttributeValue string `json:"attributeValue"`
}

func NewExternalAssetOwnerLoanAttributeValueData(snapshotID int64, attributeValue string) *ExternalAssetOwnerLoanAttributeValueData {
	return &ExternalAssetOwnerLoanAttributeValueData{
		SnapshotID:     snapshotID,
		AttributeValue: attributeValue,
	}
}
