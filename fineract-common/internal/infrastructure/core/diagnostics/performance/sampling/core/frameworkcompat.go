package sampling

import (
	"fmt"
	"reflect"
	"time"
)

type FineractProperties struct {
	Sampling struct {
		Enabled        bool
		SampledClasses string
		SamplingRate   int
		ResetPeriodSec int
	}
}

func loadClass(name string) (reflect.Type, error) {
	return nil, fmt.Errorf("not implemented")
}

func measure[T any](fn func() T, cb func(time.Duration)) T {
	start := time.Now()
	res := fn()
	cb(time.Since(start))
	return res
}
