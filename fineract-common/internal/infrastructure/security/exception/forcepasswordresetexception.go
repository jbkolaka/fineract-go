package exception

// ForcePasswordResetException is thrown when the force password reset
// configuration is invalid.
type ForcePasswordResetException struct{}

func NewForcePasswordResetException() *ForcePasswordResetException {
	return &ForcePasswordResetException{}
}

func (e *ForcePasswordResetException) Error() string {
	return "Force password reset exception"
}
