package domain

// CodeRepository is the repository for Code.
type CodeRepository interface {
	JpaRepository[*Code, int64]
	JpaSpecificationExecutor[*Code]

	FindOneByName(name string) (*Code, error)
}
