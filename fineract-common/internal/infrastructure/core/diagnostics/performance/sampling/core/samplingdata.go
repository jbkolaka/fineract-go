package sampling

import "time"

// SamplingData holds the collected sampling timings.
type SamplingData struct {
	timings map[string][]time.Duration
}

func NewSamplingData(timings map[string][]time.Duration) *SamplingData {
	copied := make(map[string][]time.Duration, len(timings))
	for k, v := range timings {
		copied[k] = append([]time.Duration(nil), v...)
	}
	return &SamplingData{timings: copied}
}

func (d *SamplingData) Timings() map[string][]time.Duration {
	return d.timings
}
