package coredomain

// FineractEvent is the base for Fineract application events.
type FineractEvent struct {
	Source  interface{}
	context *FineractContext
}

func NewFineractEvent(source interface{}, context *FineractContext) *FineractEvent {
	return &FineractEvent{Source: source, context: context}
}

func (e *FineractEvent) GetContext() *FineractContext {
	return e.context
}
