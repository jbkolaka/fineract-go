package sampling

import (
	"reflect"
	"sync"
)

// SamplingServiceFactory creates SamplingService instances per class.
type SamplingServiceFactory struct {
	services              sync.Map // map[reflect.Type]SamplingService
	samplingConfiguration *SamplingConfiguration
}

func NewSamplingServiceFactory(samplingConfiguration *SamplingConfiguration) *SamplingServiceFactory {
	return &SamplingServiceFactory{samplingConfiguration: samplingConfiguration}
}

func (f *SamplingServiceFactory) ForClass(contextClass reflect.Type) SamplingService {
	if actual, ok := f.services.Load(contextClass); ok {
		return actual.(SamplingService)
	}
	if f.samplingConfiguration.IsSamplingEnabled() && f.samplingConfiguration.IsSamplingConfiguredForClass(contextClass) {
		service := NewInMemorySamplingService(f.samplingConfiguration.GetSamplingRate())
		f.services.Store(contextClass, service)
		return service
	}
	service := NewNoopSamplingService()
	f.services.Store(contextClass, service)
	return service
}

func (f *SamplingServiceFactory) DoWithAll(c func(map[reflect.Type]SamplingService)) {
	services := make(map[reflect.Type]SamplingService)
	f.services.Range(func(key, value interface{}) bool {
		services[key.(reflect.Type)] = value.(SamplingService)
		return true
	})
	c(services)
}
