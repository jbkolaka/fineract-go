package config

// DatabaseUnavailableFilterConfig registers the DatabaseUnavailableFilter.
//
// In Java a Filter bean is added to the servlet container with the position
// given by its Ordered implementation, ahead of the Spring Security filter
// chain. In Go, register the filter ahead of the security middleware chain.
type DatabaseUnavailableFilterConfig struct{}

func NewDatabaseUnavailableFilterConfig() *DatabaseUnavailableFilterConfig {
	return &DatabaseUnavailableFilterConfig{}
}

// DatabaseUnavailableFilter returns the filter.
func (c *DatabaseUnavailableFilterConfig) DatabaseUnavailableFilter() *DatabaseUnavailableFilter {
	return NewDatabaseUnavailableFilter()
}
