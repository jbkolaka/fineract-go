package util

import (
	"fmt"
)

type LoopBody[T any] func(T)

func RunSafeDoWhileLoop[T any](maxIterations int, context T, condition func(T) bool, body LoopBody[T]) error {
	if condition == nil || body == nil {
		return fmt.Errorf("loop condition and body are required")
	}
	for count := 0; ; count++ {
		if count >= maxIterations {
			return fmt.Errorf("Loop exceeded %d iterations. Possible infinite loop.", maxIterations)
		}
		body(context)
		if !condition(context) {
			return nil
		}
	}
}

func RunSafeWhileLoop[T any](maxIterations int, context T, condition func(T) bool, body LoopBody[T]) error {
	if condition == nil || body == nil {
		return fmt.Errorf("loop condition and body are required")
	}
	count := 0
	for condition(context) {
		if count >= maxIterations {
			return fmt.Errorf("Loop exceeded %d iterations. Possible infinite loop.", maxIterations)
		}
		body(context)
		count++
	}
	return nil
}
