package domain

// GlobalConfigurationRepository is the repository for GlobalConfigurationProperty.
type GlobalConfigurationRepository interface {
	JpaRepository[*GlobalConfigurationProperty, int64]
	JpaSpecificationExecutor[*GlobalConfigurationProperty]

	FindOneByName(name string) (*GlobalConfigurationProperty, error)

	// FindAllReadOnly loads every property without registering the instances in
	// the persistence unit of work: the result is a read-only snapshot served
	// from the transaction-scoped cache, so it must not carry change-tracking
	// cost or be flushed back. Callers that modify a property must load it with
	// FindOneByName.
	FindAllReadOnly() ([]*GlobalConfigurationProperty, error)
}
