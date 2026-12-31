// Source: fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/boot/FineractWebApplicationConfiguration.java
package boot

import "log"

// FineractWebApplicationConfiguration is the base configuration for the web
// application mode.
//
// In Java this is a Spring @Configuration with @EnableAutoConfiguration,
// @EnableTransactionManagement, @EnableWebSecurity, @ComponentScan and
// @IntegrationComponentScan. Go has no annotation-driven configuration; the
// equivalent wiring (auto-configuration exclusions, transaction management,
// security, component scanning, integration scanning) is done by your
// application setup code.
//
// The Java class is abstract (with the comment "The class needs to be abstract
// for some reason, otherwise the tests start to fail...") — in Go there's no
// abstract class; the struct is usable directly.
type FineractWebApplicationConfiguration struct{}

func NewFineractWebApplicationConfiguration() *FineractWebApplicationConfiguration {
	return &FineractWebApplicationConfiguration{}
}

// AfterPropertiesSet logs the web application mode warning. In Java this is the
// InitializingBean.afterPropertiesSet lifecycle hook; call it explicitly during
// startup.
func (c *FineractWebApplicationConfiguration) AfterPropertiesSet() error {
	log.Printf("warn: Fineract is running in web application mode")
	return nil
}
