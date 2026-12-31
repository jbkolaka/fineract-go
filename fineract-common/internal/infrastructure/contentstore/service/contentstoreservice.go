package service

import (
	"io"

	contentstoredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/contentstore/data"
)

const (
	ExtensionRegex = `^.+\\..+$`
	Delimiter      = "/"
)

// ContentStoreService reads and writes content.
type ContentStoreService interface {
	Download(path string) (io.Reader, error)
	Upload(path string, is io.Reader, mimeType string) (string, error)
	Delete(path string) error
	GetType() contentstoredata.ContentStoreType
	GetDelimiter() string
}

// DefaultGetDelimiter returns the default delimiter, matching the Java default
// method.
func DefaultGetDelimiter() string {
	return Delimiter
}
