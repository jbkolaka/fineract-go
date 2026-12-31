package sampling

// SamplingService samples the execution time of operations.
type SamplingService interface {
	// Sample runs the given Runnable under sampling.
	SampleRunnable(key string, r func())
	// SampleAny runs the given function under sampling and returns its result.
	SampleAny(key string, fn func() interface{}) interface{}
	// Reset clears the sampling data.
	Reset()
	// GetSamplingData returns the collected sampling data.
	GetSamplingData() *SamplingData
}
