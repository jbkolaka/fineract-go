package domain

// ExternalServicesPropertiesRepository is the repository for
// ExternalServicesProperties.
type ExternalServicesPropertiesRepository interface {
	JpaRepository[*ExternalServicesProperties, *ExternalServicePropertiesPK]
	JpaSpecificationExecutor[*ExternalServicesProperties]

	FindOneByExternalServicePropertiesPK(name string, externalServiceID int64) (*ExternalServicesProperties, error)
}
