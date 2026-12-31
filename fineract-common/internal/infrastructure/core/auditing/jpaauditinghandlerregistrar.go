package auditing

// Container is the DI container contract used to register beans at startup.
type Container interface {
	RegisterSingleton(name string, instance interface{})
}

// JpaAuditingHandlerRegistrar registers the CustomAuditingHandler.
//
// In Java this implements Spring's ImportBeanDefinitionRegistrar to register the
// jpaAuditingHandler bean. Go has no Spring bean definition registry; in Go
// this becomes a plain registration function that your DI container or
// application startup calls.
func RegisterJpaAuditingHandler(container Container, auditorAware AuditorAware) {
	// Deliberately a singleton, which is also what Spring Data own auditing
	// registrar uses. Since Spring Data Commons 4.x the AuditingHandler
	// constructor walks every persistent entity to build its auditing metadata,
	// so a prototype rebuilt that whole mapping-context scan on every command.
	// The prototype scope existed only to keep the mutable DateTimeProvider per
	// caller; CustomAuditingHandler now keeps that choice in a thread local, so
	// a shared instance is safe.
	container.RegisterSingleton("jpaAuditingHandler", NewCustomAuditingHandler(auditorAware))
}
