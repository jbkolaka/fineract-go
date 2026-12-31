package config

import "strings"

// MetricsConfig configures metrics.
type MetricsConfig struct{}

func NewMetricsConfig() *MetricsConfig {
	return &MetricsConfig{}
}

func (c *MetricsConfig) TimedAspect(registry MeterRegistry) *TimedAspect {
	return NewTimedAspect(registry)
}

// JerseyServletObservationPredicate skips the servlet observation for requests
// to the Jersey application, which records http.server.requests with the
// resource template itself; otherwise each API request is counted twice, once
// with uri="UNKNOWN". Applies only while Jersey's own observation is
// registered, so excluding it brings the servlet observation back.
func (c *MetricsConfig) JerseyServletObservationPredicate(
	beanFactory ListableBeanFactory,
	jerseyApplicationPath ObjectProvider[JerseyApplicationPath],
) ObservationPredicate {
	jerseyPrefix := singletonSupplier(func() (string, bool) {
		if beanFactory.ContainsBean(JerseyObservationCustomizer) {
			return jerseyApplicationPath.GetObject().Prefix() + "/", true
		}
		return "", false
	})
	return func(name string, context interface{}) bool {
		serverContext, ok := context.(ServerRequestObservationContext)
		if !ok {
			return true
		}
		request := serverContext.Carrier()
		prefix, present := jerseyPrefix.Get()
		if !present {
			return true
		}
		return !strings.HasPrefix(request.RequestURI(), request.ContextPath()+prefix)
	}
}
