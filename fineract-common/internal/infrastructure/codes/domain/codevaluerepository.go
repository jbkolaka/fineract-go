package domain

// CodeValueRepository is the repository for CodeValue.
type CodeValueRepository interface {
	JpaRepository[*CodeValue, int64]
	JpaSpecificationExecutor[*CodeValue]

	FindByCodeNameAndID(codeName string, id int64) (*CodeValue, error)
	FindByCodeNameAndLabel(codeName, label string) (*CodeValue, error)
	FindByCodeName(codeName string) ([]*CodeValue, error)
}
