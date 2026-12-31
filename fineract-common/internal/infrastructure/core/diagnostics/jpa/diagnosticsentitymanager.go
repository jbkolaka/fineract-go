package jpa

// DiagnosticsEntityManager can be used for debugging purposes to access the
// current transaction-bound EntityManager instance.
//
// In Java this is a @Profile("diagnostics") @Component with static methods
// accessing a static ApplicationContext. Go has no Spring profiles or static
// application context — this becomes a package-level registration with static
// accessors, enabled by your application wiring when the diagnostics mode is
// active.
type DiagnosticsEntityManager struct{}

var applicationContext interface{}

// SetApplicationContext stores the application context for the static
// accessors. In Java this is the ApplicationContextAware callback; call it
// during application startup.
func SetApplicationContext(ctx interface{}) {
	applicationContext = ctx
}

// CurrentEntityManager returns the current transaction-bound EntityManager.
func CurrentEntityManager() interface{} {
	emf := applicationContext.(interface{ GetBean(interface{}) interface{} }).GetBean(EntityManagerFactoryType)
	return EntityManagerFactoryUtilsGetTransactionalEntityManager(emf)
}

// CurrentChanges returns the current unit of work change set.
func CurrentChanges() interface{} {
	return CurrentEntityManagerGetUnitOfWork().GetCurrentChanges()
}
