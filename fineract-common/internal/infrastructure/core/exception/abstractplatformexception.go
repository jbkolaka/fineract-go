package coreexception

import "fmt"

// AbstractPlatformException is the base for platform exceptions with
// internationalization support (its message can be translated).
type AbstractPlatformException struct {
	GlobalisationMessageCode string
	DefaultUserMessage       string
	DefaultUserMessageArgs   []interface{}
	cause                    error
}

func NewAbstractPlatformException(globalisationMessageCode, defaultUserMessage string) *AbstractPlatformException {
	return &AbstractPlatformException{
		GlobalisationMessageCode: globalisationMessageCode,
		DefaultUserMessage:       defaultUserMessage,
		DefaultUserMessageArgs:   []interface{}{},
	}
}

func NewAbstractPlatformExceptionWithCause(globalisationMessageCode, defaultUserMessage string, cause error) *AbstractPlatformException {
	return &AbstractPlatformException{
		GlobalisationMessageCode: globalisationMessageCode,
		DefaultUserMessage:       defaultUserMessage,
		DefaultUserMessageArgs:   []interface{}{},
		cause:                    cause,
	}
}

func NewAbstractPlatformExceptionWithArgs(globalisationMessageCode, defaultUserMessage string, defaultUserMessageArgs ...interface{}) *AbstractPlatformException {
	return &AbstractPlatformException{
		GlobalisationMessageCode: globalisationMessageCode,
		DefaultUserMessage:       defaultUserMessage,
		DefaultUserMessageArgs:   filterThrowableCause(defaultUserMessageArgs),
		cause:                    findThrowableCause(defaultUserMessageArgs),
	}
}

func findThrowableCause(args []interface{}) error {
	for _, arg := range args {
		if err, ok := arg.(error); ok {
			return err
		}
	}
	return nil
}

func filterThrowableCause(args []interface{}) []interface{} {
	if args == nil {
		return []interface{}{}
	}
	filtered := make([]interface{}, 0, len(args))
	for _, arg := range args {
		if _, isErr := arg.(error); !isErr {
			filtered = append(filtered, arg)
		}
	}
	return filtered
}

func (e *AbstractPlatformException) Error() string {
	return e.DefaultUserMessage
}

func (e *AbstractPlatformException) Unwrap() error {
	return e.cause
}

func (e *AbstractPlatformException) String() string {
	return fmt.Sprintf("AbstractPlatformException{globalisationMessageCode=%s, defaultUserMessage=%s}",
		e.GlobalisationMessageCode, e.DefaultUserMessage)
}
