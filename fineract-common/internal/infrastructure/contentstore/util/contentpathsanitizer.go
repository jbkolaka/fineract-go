package util

// ContentPathSanitizer sanitizes a content path.
type ContentPathSanitizer interface {
	Sanitize(path string) string
}
