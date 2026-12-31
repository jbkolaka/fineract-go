package performance

import "time"

// MeasuringUtil provides helpers for measuring execution time.
type MeasuringUtil struct{}

// MeasureRunnable measures the execution time of the given function and calls
// the consumer with the duration.
func MeasureRunnable(r func(), c func(time.Duration)) {
	MeasureFunc(func() interface{} {
		r()
		return nil
	}, c)
}

// MeasureFunc measures the execution time of the given function and calls the
// consumer with the duration.
func MeasureFunc[T any](s func() T, c func(time.Duration)) T {
	return MeasureFuncWithResult(s, func(_ T, d time.Duration) {
		c(d)
	})
}

// MeasureFuncWithResult measures the execution time of the given function and
// calls the consumer with the result and the duration.
func MeasureFuncWithResult[T any](s func() T, c func(T, time.Duration)) T {
	start := time.Now()
	var result T
	defer func() {
		duration := time.Since(start)
		c(result, duration)
	}()
	result = s()
	return result
}
