package sampling

import (
	"log"
	"reflect"
	"strings"
	"sync"
	"time"
)

// SamplingConfiguration configures which classes are sampled.
type SamplingConfiguration struct {
	classesToSample sync.Map // map[reflect.Type]struct{}
	properties      *FineractProperties
}

func NewSamplingConfiguration(properties *FineractProperties) *SamplingConfiguration {
	return &SamplingConfiguration{properties: properties}
}

// AfterPropertiesSet loads the classes to sample from the configuration. In
// Java this is the InitializingBean lifecycle hook; call it explicitly during
// startup.
func (c *SamplingConfiguration) AfterPropertiesSet() error {
	if !c.properties.Sampling.Enabled {
		return nil
	}
	sampledClasses := c.properties.Sampling.SampledClasses
	for _, fqdn := range strings.Split(sampledClasses, ",") {
		trimmedFQDN := strings.TrimSpace(fqdn)
		if trimmedFQDN == "" {
			continue
		}
		aClass, err := loadClass(trimmedFQDN)
		if err != nil {
			// ignore exception and proceed with other classes to sample
			log.Printf("info: Cannot load class for sampling [%s]", trimmedFQDN)
			continue
		}
		c.classesToSample.Store(aClass, struct{}{})
	}
	return nil
}

func (c *SamplingConfiguration) IsSamplingConfiguredForClass(contextClass reflect.Type) bool {
	found := false
	c.classesToSample.Range(func(key, value interface{}) bool {
		if key.(reflect.Type).AssignableTo(contextClass) {
			found = true
			return false
		}
		return true
	})
	return found
}

func (c *SamplingConfiguration) IsSamplingEnabled() bool {
	return c.properties.Sampling.Enabled
}

func (c *SamplingConfiguration) GetSamplingRate() int {
	return c.properties.Sampling.SamplingRate
}

func (c *SamplingConfiguration) GetResetPeriod() time.Duration {
	return time.Duration(c.properties.Sampling.ResetPeriodSec) * time.Second
}
