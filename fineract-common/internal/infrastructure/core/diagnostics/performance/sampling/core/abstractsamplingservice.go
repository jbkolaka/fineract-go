package sampling

import (
	"sync"
	"sync/atomic"
	"time"
)

// AbstractSamplingService is the base implementation of SamplingService.
type AbstractSamplingService struct {
	sampleCounters sync.Map // map[string]*atomic.Int64 (counter per key)
	samplingRate   int
}

func NewAbstractSamplingService(samplingRate int) *AbstractSamplingService {
	if samplingRate < 1 {
		panic("samplingRate cannot be less than 1")
	}
	return &AbstractSamplingService{samplingRate: samplingRate}
}

// SampleRunnable runs the given function under sampling.
func (s *AbstractSamplingService) SampleRunnable(key string, r func()) {
	s.SampleFunc(key, func() interface{} {
		r()
		return nil
	})
}

func (s *AbstractSamplingService) SampleAny(key string, fn func() interface{}) interface{} {
	return s.SampleFunc(key, fn)
}

// SampleFunc runs the given function under sampling and returns its result.
func (s *AbstractSamplingService) SampleFunc[T any](key string, fn func() T) T {
	counter := s.counter(key)
	sampleCount := counter.Add(1) - 1
	if sampleCount >= int64(s.samplingRate) {
		counter.Store(0)
		sampleCount = 0
	}
	shouldTakeSample := sampleCount == 0

	if shouldTakeSample {
		return measure(fn, func(duration time.Duration) {
			s.takeSample(key, duration)
		})
	}
	return fn()
}

func (s *AbstractSamplingService) counter(key string) *atomic.Int64 {
	actual, _ := s.sampleCounters.LoadOrStore(key, new(atomic.Int64))
	return actual.(*atomic.Int64)
}

// Reset clears the sampling data.
func (s *AbstractSamplingService) Reset() {
	s.sampleCounters.Range(func(key, value interface{}) bool {
		s.sampleCounters.Delete(key)
		return true
	})
	s.DoReset()
}

// DoReset can be overridden by subclasses to do specific cleanup.
func (s *AbstractSamplingService) DoReset() {}

// takeSample is implemented by subclasses.
func (s *AbstractSamplingService) takeSample(key string, duration time.Duration) {}
