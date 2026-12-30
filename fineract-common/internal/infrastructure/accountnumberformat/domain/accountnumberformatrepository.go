package domain

// AccountNumberFormatRepository is the repository for AccountNumberFormat.
type AccountNumberFormatRepository interface {
	JpaRepository[*AccountNumberFormat, int64]
	JpaSpecificationExecutor[*AccountNumberFormat]

	FindOneByAccountTypeEnum(accountTypeEnum int) (*AccountNumberFormat, error)
}
