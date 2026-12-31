package serialization

import (
	"fmt"
	"runtime/debug"
)

// ThrowableSerialization serializes a throwable (its stack trace) to a string.
//
// In Java this writes the Throwable.printStackTrace output to a string buffer.
// Go's error has no built-in stack trace — the Go equivalent captures the
// current stack via debug.Stack() (if the error carries its own stack trace, e.g.
// github.com/pkg/errors, extract that instead).
type ThrowableSerialization struct{}

func SerializeThrowable(e error) string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("%s\n%s", e.Error(), string(debug.Stack()))
}
