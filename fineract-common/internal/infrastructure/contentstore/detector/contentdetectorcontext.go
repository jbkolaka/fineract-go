package detector

import "io"

// ContentDetectorContext holds the context for content detection.
type ContentDetectorContext struct {
	InputStream        io.Reader `json:"-"`
	InputStreamEnabled bool      `json:"inputStreamEnabled"`
	FileName           string    `json:"fileName"`
	MimeType           string    `json:"mimeType"`
	Extension          string    `json:"extension"`
	Format             string    `json:"format"`
}

// Clone returns a copy of the context with the given mime type, extension and
// format.
func (c *ContentDetectorContext) CloneWithMetadata(mimeType, extension, format string) *ContentDetectorContext {
	return &ContentDetectorContext{
		InputStream:        c.InputStream,
		InputStreamEnabled: c.InputStreamEnabled,
		FileName:           c.FileName,
		MimeType:           mimeType,
		Extension:          extension,
		Format:             format,
	}
}

// CloneWithStream returns a copy of the context with the given input stream,
// mime type, extension and format.
func (c *ContentDetectorContext) CloneWithStream(inputStream io.Reader, mimeType, extension, format string) *ContentDetectorContext {
	return &ContentDetectorContext{
		InputStream:        inputStream,
		InputStreamEnabled: c.InputStreamEnabled,
		FileName:           c.FileName,
		MimeType:           mimeType,
		Extension:          extension,
		Format:             format,
	}
}
