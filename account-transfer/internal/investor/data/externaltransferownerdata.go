// Source: fineract-investor/src/main/java/org/apache/fineract/investor/data/ExternalTransferOwnerData.java
package data

// ExternalTransferOwnerData mirrors org.apache.fineract.investor.data.ExternalTransferOwnerData.
type ExternalTransferOwnerData struct {
	ExternalID string `json:"externalId"`
	ID         *int64 `json:"id,omitempty"`
}

// NewExternalTransferOwnerData creates an ExternalTransferOwnerData with the given external ID.
func NewExternalTransferOwnerData(externalID string) *ExternalTransferOwnerData {
	return &ExternalTransferOwnerData{ExternalID: externalID}
}
