package coreexception

import (
	"fmt"

	core "github.com/jbkolaka/fineract-go/fineract-common/core"
)

// ErrorHandlerGetMappable translates a persistence/data-integrity error into a
// platform error. The original error is reported in the developer message.
func ErrorHandlerGetMappable(cause error, code, message string) error {
	if cause == nil {
		return NewPlatformDataIntegrityExceptionWithParam(code, message, "id")
	}
	if err, ok := cause.(*PlatformDataIntegrityException); ok {
		return err
	}
	if he, ok := core.ToHTTPError(cause); ok {
		return he
	}
	return NewPlatformDataIntegrityExceptionWithParam(code, fmt.Sprintf("%s: %v", message, cause), "id")
}
