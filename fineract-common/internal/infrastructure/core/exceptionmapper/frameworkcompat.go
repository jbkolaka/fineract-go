package exceptionmapper


type Response struct {
	Status  int
	Entity  interface{}
	Headers map[string]string
}

func NewResponse(status int, entity interface{}) Response {
	return Response{Status: status, Entity: entity}
}

func NewResponseWithHeaders(status int, entity interface{}, headers map[string]string) Response {
	return Response{Status: status, Entity: entity, Headers: headers}
}

type HTTPResponseWriter interface {
	ResetBuffer()
	SetStatus(int)
	SetHeader(string, string)
	SetContentType(string)
	SetCharacterEncoding(string)
	Write([]byte) (int, error)
}

type ObjectOptimisticLockingFailureException struct{}

func (ObjectOptimisticLockingFailureException) PersistentClassName() string { return "" }
func (ObjectOptimisticLockingFailureException) Identifier() interface{ String() string } {
	return nil
}

type ConstraintViolation interface {
	MessageTemplate() string
	Message() string
	PropertyPath() string
}

type ConstraintViolationException struct {
	violations []ConstraintViolation
}

func (e ConstraintViolationException) ConstraintViolations() []ConstraintViolation {
	return e.violations
}

type InvalidInstanceTypeMethodException struct {
	method string
}

func (e InvalidInstanceTypeMethodException) Method() string { return e.method }
func (ObjectOptimisticLockingFailureException) Error() string { return "" }
func (InvalidInstanceTypeMethodException) Error() string { return "" }
func (ConstraintViolationException) Error() string { return "" }

func optimisticLockQuery(err error) interface{} { return nil }

// add Write to HTTPResponseWriter via interface update not possible here; redefine interface above? We'll instead append method to interface by editing file.
