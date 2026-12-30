package domain

// JpaRepository mirrors the Spring Data JpaRepository contract used by the
// configuration domain repository interfaces.
type JpaRepository[T any, ID any] interface {
	FindByID(id ID) (T, error)
	Save(entity T) (T, error)
	SaveAndFlush(entity T) (T, error)
	Delete(entity T) error
	Flush() error
}

// JpaSpecificationExecutor mirrors Spring Data's JpaSpecificationExecutor.
type JpaSpecificationExecutor[T any] interface{}
