package samplingsupport

import (
	"strings"

	sampling "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/diagnostics/performance/sampling/core"
)

// SamplingMethodInterceptor intercepts method invocations and samples their
// execution time.
//
// In Java this is an AOP Alliance MethodInterceptor used by Spring's proxy
// machinery. Go has no AOP method interception — the equivalent depends on
// your approach: middleware wrapping, code generation, or manual wrapping. This
// struct provides the sampling key construction and sampling logic that the
// interceptor performs.
type SamplingMethodInterceptor struct {
	samplingService sampling.SamplingService
}

func NewSamplingMethodInterceptor(samplingService sampling.SamplingService) *SamplingMethodInterceptor {
	return &SamplingMethodInterceptor{samplingService: samplingService}
}

// Invoke wraps the given invocation with sampling.
func (i *SamplingMethodInterceptor) Invoke(methodName string, parameterTypes []string, proceed func() interface{}) interface{} {
	samplingKey := methodName + formatArguments(parameterTypes)
	return i.samplingService.SampleAny(samplingKey, func() interface{} {
		return proceed()
	})
}

// formatArguments formats the parameter type names, matching the Java
// getFormattedArguments.
func formatArguments(parameterTypes []string) string {
	if len(parameterTypes) == 0 {
		return ""
	}
	return "(" + strings.Join(parameterTypes, ",") + ")"
}
