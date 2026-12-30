package async

import "log"

// CustomAsyncExceptionHandler handles uncaught exceptions from async tasks.
//
// In Java this implements Spring's AsyncUncaughtExceptionHandler; Go has no
// direct equivalent (async work is done with goroutines, and panics must be
// recovered explicitly). This type is the Go counterpart that logs the panic
// and the method/parameter values — call it from a deferred recover in the
// goroutine running the async task.
type CustomAsyncExceptionHandler struct{}

func NewCustomAsyncExceptionHandler() *CustomAsyncExceptionHandler {
	return &CustomAsyncExceptionHandler{}
}

// HandleUncaughtException logs the uncaught throwable, the method name and the
// parameter values.
func (h *CustomAsyncExceptionHandler) HandleUncaughtException(throwable interface{}, methodName string, params ...interface{}) {
	log.Printf("error: Exception: %v", throwable)
	log.Printf("error: Method name - %s", methodName)
	for _, param := range params {
		log.Printf("error: Parameter value - %v", param)
	}
}
