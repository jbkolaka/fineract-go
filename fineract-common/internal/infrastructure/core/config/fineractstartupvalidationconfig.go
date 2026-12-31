package config

import "log"

// FineractStartupValidationConfig terminates the application when startup
// validation fails.
//
// In Java this is a @Component with @Order(HIGHEST_PRECEDENCE) and
// @Conditional(FineractValidationCondition.class). Go has no such annotations —
// gate the registration on the FineractValidationCondition and run the check
// at highest priority during startup.
type FineractStartupValidationConfig struct {
	applicationContext ApplicationContext
}

func NewFineractStartupValidationConfig(applicationContext ApplicationContext) *FineractStartupValidationConfig {
	return &FineractStartupValidationConfig{applicationContext: applicationContext}
}

// AfterPropertiesSet terminates the application when validation fails.
func (c *FineractStartupValidationConfig) AfterPropertiesSet() error {
	c.terminateApplication()
	return nil
}

func (c *FineractStartupValidationConfig) terminateApplication() {
	log.Printf("error: The application startup fails on validations. Please check the log above for the details")
	if closable, ok := c.applicationContext.(interface{ Close() }); ok {
		closable.Close()
	}
}
