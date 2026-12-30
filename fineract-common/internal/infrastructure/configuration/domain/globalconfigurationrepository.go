package domain

// GlobalConfigurationRepository is the repository for
// GlobalConfigurationProperty.
type GlobalConfigurationRepository interface {
	FindByID(id int64) (*GlobalConfigurationProperty, error)
	FindOneByName(name string) (*GlobalConfigurationProperty, error)
	FindOneByNameForUpdate(name string) (*GlobalConfigurationProperty, error)
	Save(entity *GlobalConfigurationProperty) (*GlobalConfigurationProperty, error)
}
