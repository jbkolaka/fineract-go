package coreexception

import (
	"errors"
	"fmt"
	"log"
	"runtime/debug"
	"strings"
)

// MultiException is an exception with multiple root causes.
//
// Intended to be used in places where N operations are performed in a loop over
// something, each of which could fail, but where we don't want to fail
// immediately but continue, and then fail at end.
//
// The failures should typically also each be logged within the loop, as they
// occur; this exception is only thrown to propagate the failure, and the caller
// may or may not log this with the details.
//
// Originally inspired by org.junit.runners.model.MultipleFailureException.
type MultiException struct {
	message    string
	throwables []error
}

func NewMultiExceptionWithMessage(message string, problems []error) (*MultiException, error) {
	if len(problems) == 0 {
		return nil, errors.New("List of Throwables must not be empty")
	}
	return &MultiException{
		message:    message,
		throwables: append([]error(nil), problems...),
	}, nil
}

func NewMultiException(problems []error) (*MultiException, error) {
	return NewMultiExceptionWithMessage(
		fmt.Sprintf("MultiException with %d contained causes (details available)", len(problems)),
		problems,
	)
}

// Causes returns the unmodifiable list of causes.
func (e *MultiException) Causes() []error {
	return append([]error(nil), e.throwables...)
}

// Error returns a message including all the causes and their stack traces.
func (e *MultiException) Error() string {
	var sb strings.Builder
	sb.WriteString(e.message)
	for i, err := range e.throwables {
		sb.WriteString("\n    ")
		sb.WriteString(fmt.Sprintf("%d. ", i+1))
		sb.WriteString(err.Error())
		sb.WriteString("\n")
		sb.WriteString(string(stackTraceOf(err)))
	}
	sb.WriteString("\n  which was itself thrown..")
	return sb.String()
}

// PrintStackTrace logs the error and each of its causes.
func (e *MultiException) PrintStackTrace() {
	log.Printf("error: %s", e.message)
	for i, err := range e.throwables {
		log.Printf("error: %d.", i+1)
		log.Printf("error: %s", err.Error())
		log.Printf("error: %s", string(stackTraceOf(err)))
	}
}

// stackTraceOf returns the stack trace associated with the error. Go's error
// type does not carry a stack trace by default; this uses debug.Stack() at the
// time of printing (the closest available) — if your errors are created with
// github.com/pkg/errors, use errors.WithStack and its StackTrace() method
// instead.
func stackTraceOf(err error) []byte {
	return debug.Stack()
}
