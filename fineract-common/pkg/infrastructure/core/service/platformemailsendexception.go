// Source: fineract-provider/src/main/java/org/apache/fineract/infrastructure/core/service/PlatformEmailSendException.java
package service

import "fmt"

// PlatformEmailSendException mirrors PlatformEmailSendException.java.
type PlatformEmailSendException struct {
	Cause error
}

// NewPlatformEmailSendException creates a new exception.
func NewPlatformEmailSendException(cause error) *PlatformEmailSendException {
	return &PlatformEmailSendException{Cause: cause}
}

func (e *PlatformEmailSendException) Error() string {
	if e == nil || e.Cause == nil {
		return "platform email send exception"
	}
	return fmt.Sprintf("platform email send exception: %v", e.Cause)
}