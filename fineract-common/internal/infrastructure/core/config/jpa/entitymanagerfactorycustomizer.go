package jpa

// EntityManagerFactoryCustomizer is a customizer interface for the
// EntityManager factories. Register an implementation of this interface and it
// will be picked up automatically.
//
// Multiple customizers can be registered and all of them will be picked up by
// the application. The order in which the customizations are applied is not
// guaranteed.
//
// In Go, implementations are collected into a slice and passed to the factory
// builder directly (no bean-scanning registration).
type EntityManagerFactoryCustomizer interface {
	// AdditionalPackagesToScan returns additional packages to scan, for example
	// in case of custom modules. Never nil.
	AdditionalPackagesToScan() []string

	// AdditionalVendorProperties returns additional vendor properties to be
	// passed to the ORM; useful in case of fine-tuning. Never nil.
	AdditionalVendorProperties() map[string]interface{}

	// AdditionalPersistenceUnitPostProcessors returns additional
	// PersistenceUnitPostProcessor configuration in case customizations are
	// required. Never nil.
	AdditionalPersistenceUnitPostProcessors() []PersistenceUnitPostProcessor
}
