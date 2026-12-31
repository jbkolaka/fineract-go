package policy

import "io"

// ContentPolicyContext holds the context for a content policy check.
type ContentPolicyContext struct {
	Path        string    `json:"path"`
	Size        *int64    `json:"size"`
	InputStream io.Reader `json:"-"`
	MimeType    string    `json:"mimeType"`
	Extension   string    `json:"extension"`
}
