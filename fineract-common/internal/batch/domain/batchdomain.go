package domain

// Header is a batch HTTP header.
type Header struct {
	name  string
	value string
}

func NewHeader(name, value string) Header {
	return Header{name: name, value: value}
}

func (h Header) Name() string  { return h.name }
func (h Header) Value() string { return h.value }

// ErrorInfo holds the status, error code, message and headers of a failed
// command.
type ErrorInfo struct {
	StatusCode int
	ErrorCode  *int
	Message    string
	Headers    map[Header]struct{}
}

func NewErrorInfo(status int, errorCode *int, message string, headers map[Header]struct{}) *ErrorInfo {
	return &ErrorInfo{
		StatusCode: status,
		ErrorCode:  errorCode,
		Message:    message,
		Headers:    headers,
	}
}

// BatchRequest is a single request in a batch.
type BatchRequest struct {
	headers     []Header
	body        string
	requestID   int64
	relativeURL string
}

func (r *BatchRequest) Headers() []Header {
	if r == nil {
		return nil
	}
	return r.headers
}

func (r *BatchRequest) Body() string {
	if r == nil {
		return ""
	}
	return r.body
}

func (r *BatchRequest) RequestID() int64 {
	if r == nil {
		return 0
	}
	return r.requestID
}

func (r *BatchRequest) RelativeURL() string {
	if r == nil {
		return ""
	}
	return r.relativeURL
}

// BatchResponse is the response for a single request in a batch.
type BatchResponse struct {
	statusCode int
	headers    []Header
	body       *string
	requestID  int64
}

func (r *BatchResponse) StatusCode() int {
	if r == nil {
		return 0
	}
	return r.statusCode
}

func (r *BatchResponse) Headers() []Header {
	if r == nil {
		return nil
	}
	return r.headers
}

func (r *BatchResponse) Body() *string {
	if r == nil {
		return nil
	}
	return r.body
}

func (r *BatchResponse) RequestID() int64 {
	if r == nil {
		return 0
	}
	return r.requestID
}
