package sampling

import "time"

// NoopSamplingService is a no-op implementation of SamplingService.
type NoopSamplingService struct{}

func NewNoopSamplingService() *NoopSamplingService {
	return &NoopSamplingService{}
}

func (s *NoopSamplingService) SampleRunnable(key string, r func()) {
	r()
}

func (s *NoopSamplingService) SampleAny(key string, fn func() interface{}) interface{} {
	return fn()
}

func (s *NoopSamplingService) SampleFunc[T any](key string, fn func() T) T {
	return fn()
}

func (s *NoopSamplingService) Reset() {}

func (s *NoopSamplingService) GetSamplingData() *SamplingData {
	return NewSamplingData(map[string][]time.Duration{})
}
