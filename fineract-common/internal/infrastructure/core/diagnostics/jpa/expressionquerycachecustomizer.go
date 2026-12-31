package jpa

import "log"

// ExpressionQueryCacheCustomizer eagerly creates EclipseLink's per-descriptor
// expression query cache during session deployment, and optionally sizes it.
//
// EclipseLink initialises DescriptorQueryManager.cachedExpressionQueries
// lazily, on first query against a descriptor. The cache is neither safely
// published nor guarded during that lazy initialisation, which is the
// intermittent EclipseLink-6168 / NPE failure mode. Initialising it during
// session deployment ensures that request threads see a fully constructed
// cache.
//
// Sizing is controlled by fineract.jpa.expressionQueryCacheMaxSize; setting it
// to 0 disables query reuse while still eagerly initialising the cache and
// closing the publish-before-prepare race.
//
// Note: in Go, the ORM (GORM/ent/etc.) has no EclipseLink descriptor query
// cache — this customizer is EclipseLink-specific and has no direct Go
// equivalent. If your Go ORM has a statement/query cache, configure it here.
type ExpressionQueryCacheCustomizer struct {
	fineractProperties *FineractProperties
}

func NewExpressionQueryCacheCustomizer(fineractProperties *FineractProperties) *ExpressionQueryCacheCustomizer {
	return &ExpressionQueryCacheCustomizer{fineractProperties: fineractProperties}
}

var _ EntityManagerFactoryCustomizer = (*ExpressionQueryCacheCustomizer)(nil)

func (c *ExpressionQueryCacheCustomizer) AdditionalPackagesToScan() []string { return nil }
func (c *ExpressionQueryCacheCustomizer) AdditionalPersistenceUnitPostProcessors() []PersistenceUnitPostProcessor { return nil }


func (c *ExpressionQueryCacheCustomizer) AdditionalVendorProperties() map[string]interface{} {
	return map[string]interface{}{
		PersistenceUnitPropertiesSessionCustomizer: SessionCustomizer(c.customize),
	}
}

func (c *ExpressionQueryCacheCustomizer) customize(session *Session) {
	maxSize := c.fineractProperties.JPA.ExpressionQueryCacheMaxSize
	customized := 0
	for _, descriptor := range session.GetDescriptors() {
		queryManager := descriptor.GetQueryManager()
		if queryManager != nil {
			queryManager.SetExpressionQueryCacheMaxSize(maxSize)
			customized++
		}
	}
	if maxSize == 0 {
		log.Printf("info: Expression query cache disabled and eagerly initialised on %d descriptor(s)", customized)
	} else {
		log.Printf("info: Expression query cache eagerly initialised with size %d on %d descriptor(s)", maxSize, customized)
	}
}
