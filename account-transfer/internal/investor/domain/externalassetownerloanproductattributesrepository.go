package domain

// ExternalAssetOwnerLoanProductAttributesRepository is the repository for
// ExternalAssetOwnerLoanProductAttributes.
type ExternalAssetOwnerLoanProductAttributesRepository interface {
	JpaRepository[*ExternalAssetOwnerLoanProductAttributes, int64]
	JpaSpecificationExecutor[*ExternalAssetOwnerLoanProductAttributes]

	ExistsByLoanProductIDAndKey(loanProductID int64, attributeKey string) (bool, error)
}
