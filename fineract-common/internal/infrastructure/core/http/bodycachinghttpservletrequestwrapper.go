package corehttp

import (
	"bufio"
	"bytes"
	"io"
)

// BodyCachingHTTPRequestWrapper wraps an HTTP request and caches its body so it
// can be read more than once.
//
// In Java this extends HttpServletRequestWrapper; Go has no servlet request
// wrapper base — the wrapper holds the cached body bytes and provides readers.
// Adapt the Request type and the method set to your router's request type (e.g.
// *http.Request).
type BodyCachingHTTPRequestWrapper struct {
	request     HTTPRequest
	cachedBody  []byte
	inputStream *bytes.Reader
}

// NewBodyCachingHTTPRequestWrapper wraps the request and reads the body into
// the cache.
func NewBodyCachingHTTPRequestWrapper(request HTTPRequest) (*BodyCachingHTTPRequestWrapper, error) {
	body, err := io.ReadAll(request.Body())
	if err != nil {
		return nil, err
	}
	return &BodyCachingHTTPRequestWrapper{
		request:     request,
		cachedBody:  body,
		inputStream: bytes.NewReader(body),
	}, nil
}

// GetInputStream returns the cached body as an io.Reader.
func (w *BodyCachingHTTPRequestWrapper) GetInputStream() io.Reader {
	return &cachedBodyServletInputStream{inputStream: w.inputStream}
}

// GetReader returns a buffered reader over the cached body.
func (w *BodyCachingHTTPRequestWrapper) GetReader() *bufio.Reader {
	return bufio.NewReader(bytes.NewReader(w.cachedBody))
}

// ResetStream resets the cached body reader to the beginning so it can be read
// again.
func (w *BodyCachingHTTPRequestWrapper) ResetStream() {
	w.inputStream = bytes.NewReader(w.cachedBody)
}

// cachedBodyServletInputStream is an io.Reader over the cached body with
// finished/ready tracking (the Go equivalent of ServletInputStream's
// isFinished/isReady).
type cachedBodyServletInputStream struct {
	inputStream *bytes.Reader
}

// IsFinished reports whether the stream has been fully consumed.
func (s *cachedBodyServletInputStream) IsFinished() bool {
	return s.inputStream.Len() == 0
}

// IsReady returns true — the cached body is always ready to read.
func (s *cachedBodyServletInputStream) IsReady() bool {
	return true
}

// SetReadListener is unsupported, matching the Java UnsupportedOperationException.
func (s *cachedBodyServletInputStream) SetReadListener(listener interface{}) {
	panic("UnsupportedOperationException")
}

// Read reads the next byte from the stream.
func (s *cachedBodyServletInputStream) Read(p []byte) (int, error) {
	return s.inputStream.Read(p)
}
