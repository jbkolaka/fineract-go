package domain

// ExternalAssetOwnerLoanAttributeSnapshotRepository is the repository for
// ExternalAssetOwnerLoanAttributeSnapshot.
type ExternalAssetOwnerLoanAttributeSnapshotRepository interface {
	JpaRepository[*ExternalAssetOwnerLoanAttributeSnapshot, int64]

	ExistsByLoanID(loanID int64) (bool, error)
	FindByLoanID(loanID int64) (*ExternalAssetOwnerLoanAttributeSnapshot, error)
	FindByLoanIDForUpdate(loanID int64) (*ExternalAssetOwnerLoanAttributeSnapshot, error)
	FindLoanLevelAttributeValue(loanID int64, attributeKey string) (*investordata.ExternalAssetOwnerLoanAttributeValueData, error)
}
