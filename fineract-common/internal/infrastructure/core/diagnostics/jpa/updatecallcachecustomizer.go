package jpa

import "log"

// UpdateCallCacheCustomizer eagerly creates EclipseLink's per-descriptor update
// call cache during session deployment, to avoid lazy initialisation under
// concurrent updates.
type UpdateCallCacheCustomizer struct {
	fineractProperties *FineractProperties
}

func NewUpdateCallCacheCustomizer(fineractProperties *FineractProperties) *UpdateCallCacheCustomizer {
	return &UpdateCallCacheCustomizer{fineractProperties: fineractProperties}
}

var _ EntityManagerFactoryCustomizer = (*UpdateCallCacheCustomizer)(nil)

func (c *UpdateCallCacheCustomizer) AdditionalPackagesToScan() []string { return nil }
func (c *UpdateCallCacheCustomizer) AdditionalPersistenceUnitPostProcessors() []PersistenceUnitPostProcessor { return nil }


func (c *UpdateCallCacheCustomizer) AdditionalVendorProperties() map[string]interface{} {
	return map[string]interface{}{
		PersistenceUnitPropertiesSessionCustomizer: SessionCustomizer(c.customize),
	}
}

func (c *UpdateCallCacheCustomizer) customize(session *Session) {
	maxSize := c.fineractProperties.JPA.UpdateCallCacheMaxSize
	customized := 0
	for _, descriptor := range session.GetDescriptors() {
		queryManager := descriptor.GetQueryManager()
		if queryManager != nil {
			queryManager.SetUpdateCallCacheSize(maxSize)
			customized++
		}
	}
	if maxSize == 0 {
		log.Printf("info: Update call cache disabled and eagerly initialised on %d descriptor(s)", customized)
	} else {
		log.Printf("info: Update call cache eagerly initialised with size %d on %d descriptor(s)", maxSize, customized)
	}
}
