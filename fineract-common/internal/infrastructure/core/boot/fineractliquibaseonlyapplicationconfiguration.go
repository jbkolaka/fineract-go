package boot

import (
	"log"
)

// FineractLiquibaseOnlyApplicationConfiguration is the configuration for the
// Liquibase-only application mode.
//
// In Java this is a Spring @Conditional configuration that enables only the
// Liquibase/migration components. Go has no conditional configuration
// annotations — enable this mode in your application wiring based on the
// FineractLiquibaseOnlyApplicationCondition equivalent.
type FineractLiquibaseOnlyApplicationConfiguration struct{}

func NewFineractLiquibaseOnlyApplicationConfiguration() *FineractLiquibaseOnlyApplicationConfiguration {
	return &FineractLiquibaseOnlyApplicationConfiguration{}
}

// AfterPropertiesSet logs the Liquibase-only mode warning. In Java this is the
// InitializingBean.afterPropertiesSet lifecycle hook; call it explicitly during
// startup.
func (c *FineractLiquibaseOnlyApplicationConfiguration) AfterPropertiesSet() error {
	log.Printf("warn: Fineract is running in Liquibase only mode")
	return nil
}
