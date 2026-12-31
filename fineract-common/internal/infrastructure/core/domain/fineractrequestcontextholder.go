package coredomain

// FineractRequestContextHolder is the common context holder to store
// environment-specific request attributes.
//
// It tries to get the attribute from the following order:
//  1. HttpServletRequest (if the parameter is not nil)
//  2. BatchRequestContextHolder if it's a batch request set in the current thread
//  3. RequestContextHolder if it exists in the current thread
type FineractRequestContextHolder struct{}

func NewFineractRequestContextHolder() *FineractRequestContextHolder {
	return &FineractRequestContextHolder{}
}

// GetAttribute gets the attribute from the thread-bound context.
func (h *FineractRequestContextHolder) GetAttribute(key string) interface{} {
	return h.GetAttributeWithRequest(key, nil)
}

// GetAttributeWithRequest gets the attribute. It checks the request attribute
// first, then the thread-bound context variables.
func (h *FineractRequestContextHolder) GetAttributeWithRequest(key string, request interface{}) interface{} {
	if request != nil {
		return requestAttribute(request, key)
	} else if IsBatchRequest() {
		if attributes := batchRequestContextHolderGetRequestAttributes(); attributes != nil {
			return attributes[key]
		}
		return nil
	} else if rc := requestContextHolderGetRequestAttributes(); rc != nil {
		return requestContextAttribute(rc, key)
	}
	return nil
}

// SetAttribute sets the attribute in the thread-bound context.
func (h *FineractRequestContextHolder) SetAttribute(key string, value interface{}) {
	h.SetAttributeWithRequest(key, value, nil)
}

// SetAttributeWithRequest sets the attribute. If the request is not nil, it
// sets the attribute in the request; otherwise it sets it in the thread-bound
// context.
func (h *FineractRequestContextHolder) SetAttributeWithRequest(key string, value interface{}, request interface{}) {
	if request != nil {
		setRequestAttribute(request, key, value)
	} else if IsBatchRequest() {
		if attributes := batchRequestContextHolderGetRequestAttributes(); attributes != nil {
			attributes[key] = value
		}
	} else if rc := requestContextHolderGetRequestAttributes(); rc != nil {
		setRequestContextAttribute(rc, key, value)
	}
}

// IsBatchRequest returns true if BatchRequestContextHolder will be set in the
// current thread.
func IsBatchRequest() bool {
	return BatchRequestContextHolderIsBatchRequest()
}

// Placeholders for the request/context attribute access — replace with your
// HTTP request/context types.
func requestAttribute(request interface{}, key string) interface{}             { return nil }
func setRequestAttribute(request interface{}, key string, value interface{})   {}
func requestContextAttribute(rc interface{}, key string) interface{}           { return nil }
func setRequestContextAttribute(rc interface{}, key string, value interface{}) {}
func requestContextHolderGetRequestAttributes() interface{}                    { return nil }
func batchRequestContextHolderGetRequestAttributes() map[string]interface{}    { return nil }
