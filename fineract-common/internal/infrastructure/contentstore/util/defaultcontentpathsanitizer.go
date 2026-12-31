package util

import (
	"log"
	"path/filepath"
	"strings"

	finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
)

// DefaultContentPathSanitizer sanitizes content paths.
type DefaultContentPathSanitizer struct {
	properties *finconfig.FineractProperties
}

func NewDefaultContentPathSanitizer(properties *finconfig.FineractProperties) *DefaultContentPathSanitizer {
	return &DefaultContentPathSanitizer{properties: properties}
}

var _ ContentPathSanitizer = (*DefaultContentPathSanitizer)(nil)

func (s *DefaultContentPathSanitizer) Sanitize(path string) string {
	sanitizedPath := filepath.Clean(path)

	log.Printf("debug: Path: %s -> %s (%s)", path, sanitizedPath, strings.ToLower(filepath.Base(sanitizedPath)))

	return sanitizedPath
}
