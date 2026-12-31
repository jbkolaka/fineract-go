// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/TransactionBoundApplicationEventPublisher.java
package service

// TransactionBoundApplicationEventPublisher is a placeholder for the Java event publisher.
type TransactionBoundApplicationEventPublisher struct {
	ApplicationEventPublisher any
}

// NewTransactionBoundApplicationEventPublisher creates a new publisher.
func NewTransactionBoundApplicationEventPublisher(publisher any) *TransactionBoundApplicationEventPublisher {
	return &TransactionBoundApplicationEventPublisher{ApplicationEventPublisher: publisher}
}

// PublishEvent publishes an event.
func (p *TransactionBoundApplicationEventPublisher) PublishEvent(event any) {
	if p != nil && p.ApplicationEventPublisher != nil {
		// no-op in stub
	}
}