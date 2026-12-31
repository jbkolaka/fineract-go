package coredomain

// ContextHolder is implemented by types that carry a FineractContext.
type ContextHolder interface {
	GetContext() *FineractContext
}
