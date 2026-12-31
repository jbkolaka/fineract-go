package sampling

import (
	"log"
	"sync"
	"time"
)

// InMemorySamplingService is an in-memory implementation of SamplingService.
type InMemorySamplingService struct {
	*AbstractSamplingService
	timings sync.Map // map[string]*[]time.Duration
}

func NewInMemorySamplingService(samplingRate int) *InMemorySamplingService {
	return &InMemorySamplingService{
		AbstractSamplingService: NewAbstractSamplingService(samplingRate),
	}
}

func (s *InMemorySamplingService) GetSamplingData() *SamplingData {
	timings := make(map[string][]time.Duration)
	s.timings.Range(func(key, value interface{}) bool {
		timings[key.(string)] = *value.(*[]time.Duration)
		return true
	})
	return NewSamplingData(timings)
}

func (s *InMemorySamplingService) takeSample(key string, duration time.Duration) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("error: Error while sampling for key [%s]: %v", key, r)
		}
	}()
	actual, _ := s.timings.LoadOrStore(key, &[]time.Duration{})
	timings := actual.(*[]time.Duration)
	*timings = append(*timings, duration)
}

func (s *InMemorySamplingService) DoReset() {
	s.timings.Range(func(key, value interface{}) bool {
		s.timings.Delete(key)
		return true
	})
}
