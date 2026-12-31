package util

// ContentPathRandomizer randomizes a path segment.
type ContentPathRandomizer interface {
	Randomize() string
}
