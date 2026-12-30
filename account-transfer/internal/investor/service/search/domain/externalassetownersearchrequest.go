package domain

import "time"

// ExternalAssetOwnerSearchRequest holds the search criteria for external asset
// owner transfers.
type ExternalAssetOwnerSearchRequest struct {
	Text              string     `json:"text"`
	SubmittedFromDate *time.Time `json:"submittedFromDate"`
	SubmittedToDate   *time.Time `json:"submittedToDate"`
	EffectiveFromDate *time.Time `json:"effectiveFromDate"`
	EffectiveToDate   *time.Time `json:"effectiveToDate"`
}
