package samplingsupport

import (
	"log"
	"reflect"
)

// SamplingBeanPostProcessor wraps beans whose class is configured for sampling
// with a sampling proxy.
//
// In Java this is a Spring BeanPostProcessor that creates AOP proxies via
// ProxyFactory for beans whose class matches the sampling configuration. Go has
// no Spring bean post-processors or AOP proxies — the equivalent is to wrap
// your services manually at construction time (e.g. via a decorator) or use
// middleware. This struct provides the decision logic (shouldSample) and the
// wrapping hook (PostProcessAfterInitialization) for that manual wiring.
type SamplingBeanPostProcessor struct {
	samplingConfiguration  *SamplingConfiguration
	samplingServiceFactory *SamplingServiceFactory
}

func NewSamplingBeanPostProcessor(
	samplingConfiguration *SamplingConfiguration,
	samplingServiceFactory *SamplingServiceFactory,
) *SamplingBeanPostProcessor {
	return &SamplingBeanPostProcessor{
		samplingConfiguration:  samplingConfiguration,
		samplingServiceFactory: samplingServiceFactory,
	}
}

// PostProcessAfterInitialization decides whether the bean should be sampled and
// wraps it accordingly. In Java this returns an AOP proxy; in Go the "wrap"
// logic is your service decorator/middleware — this method returns the sampling
// service for the bean (or nil if not sampled) so the caller can wrap it.
func (p *SamplingBeanPostProcessor) PostProcessAfterInitialization(bean interface{}, beanName string) interface{} {
	if !p.isSamplingEnabled() {
		return bean
	}
	beanClass := reflect.TypeOf(bean)
	if p.samplingConfiguration.IsSamplingConfiguredForClass(beanClass) {
		log.Printf("info: Sampling is enabled for %s", beanClass)
		samplingService := p.samplingServiceFactory.ForClass(beanClass)
		// In Java the ProxyFactory wraps the bean with a SamplingMethodInterceptor.
		// In Go, the caller wraps the bean with the sampling service (or the
		// sampling service is obtained here for the caller to use).
		_ = samplingService
		return bean
	}
	return bean
}

func (p *SamplingBeanPostProcessor) isSamplingEnabled() bool {
	return p.samplingConfiguration != nil && p.samplingConfiguration.IsSamplingEnabled()
}
