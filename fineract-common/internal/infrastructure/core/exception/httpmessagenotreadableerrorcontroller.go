package coreexception

import (
	"log"
	"net/http"
	"reflect"

	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// InvalidFormatException describes a value that could not be parsed into the
// expected target type.
type InvalidFormatException struct {
	targetType interface{}
	path       []invalidFormatField
	value      string
}

type invalidFormatField struct {
	fieldName string
}

func (f invalidFormatField) FieldName() string { return f.fieldName }

func (e *InvalidFormatException) TargetType() interface{}    { return e.targetType }
func (e *InvalidFormatException) Path() []invalidFormatField { return e.path }
func (e *InvalidFormatException) Value() string              { return e.value }

func (e *InvalidFormatException) Error() string { return "invalid format" }

// HTTPMessageNotReadableErrorController maps HttpMessageNotReadableException to
// a 400 Bad Request response.
//
// In Java this is a JAX-RS @Provider/@Component implementing ExceptionMapper.
// Go has no JAX-RS; this becomes an error-mapper function for your router.
type HTTPMessageNotReadableErrorController struct{}

func NewHTTPMessageNotReadableErrorController() *HTTPMessageNotReadableErrorController {
	return &HTTPMessageNotReadableErrorController{}
}

func (c *HTTPMessageNotReadableErrorController) ToResponse(exception error) (int, *coredata.APIParameterError, error) {
	mostSpecificException := FindMostSpecificException(exception)
	log.Printf("warn: Exception occurred: %v", mostSpecificException)

	var apiError *coredata.APIParameterError
	if invalidFormatException, ok := mostSpecificException.(*InvalidFormatException); ok && isNumberType(invalidFormatException.TargetType()) {
		apiError = c.numericFormatError(invalidFormatException)
	} else {
		apiError = coredata.APIParameterErrorGeneralError("error.msg.invalid.json.data",
			"The referenced JSON data is invalid, validate date format as yyyy-MM-dd or other cases like String instead of Number")
	}

	return http.StatusBadRequest, apiError, nil
}

func (c *HTTPMessageNotReadableErrorController) numericFormatError(exception *InvalidFormatException) *coredata.APIParameterError {
	parameterName := ""
	if len(exception.Path()) > 0 {
		parameterName = exception.Path()[len(exception.Path())-1].FieldName()
	}
	return coredata.APIParameterErrorParameterErrorWithValue("validation.msg.invalid.decimal.format",
		"The parameter `"+parameterName+"` has value: "+exception.Value()+" which is not a valid number.",
		parameterName, exception.Value())
}

func isNumberType(targetType interface{}) bool {
	if targetType == nil {
		return false
	}
	kind := reflect.TypeOf(targetType).Kind()
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}
	if kind == reflect.Ptr {
		return isNumberType(reflect.Zero(reflect.TypeOf(targetType).Elem()).Interface())
	}
	return false
}

func (c *HTTPMessageNotReadableErrorController) ErrorCode() int {
	return 4001
}
