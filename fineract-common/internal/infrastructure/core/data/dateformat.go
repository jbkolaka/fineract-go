package data

import (
	"strings"
	"time"
)

const (
	invalidDateFormatMessage = "validation.msg.invalid.dateFormat.format"
	validationErrorMessage   = "Validation errors exist."
	dateFormatNullMessage    = "Dateformat is null"
	invalidDateFormatPrefix  = "Invalid dateFormat: `"
	timePattern              = " 15:04:05"
	yearPatternOld           = "yyyy"
	yearPatternNew           = "uuuu"
)

// DateFormat is a validated date format.
type DateFormat struct {
	dateFormat string
}

func (d *DateFormat) DateFormat() string {
	return d.dateFormat
}

func NewDateFormat(rawDateFormat string) (*DateFormat, error) {
	if strings.TrimSpace(rawDateFormat) == "" {
		error := APIParameterErrorParameterErrorSimple(invalidDateFormatMessage, dateFormatNullMessage, "dateFormat", rawDateFormat)
		return nil, newPlatformAPIDataValidationException(invalidDateFormatMessage, validationErrorMessage, []*APIParameterError{error})
	}
	compatibleDateFormat := strings.ReplaceAll(rawDateFormat, yearPatternOld, yearPatternNew)
	if err := validateDateFormat(compatibleDateFormat); err != nil {
		return nil, err
	}
	return &DateFormat{dateFormat: compatibleDateFormat}, nil
}

func validateDateFormat(dateTimeFormat string) error {
	// Go has no DateTimeFormatter pattern validation equivalent — time.Parse
	// uses a reference layout (e.g. "2006-01-02 15:04:05"). The Java pattern
	// (e.g. "yyyy-MM-dd") is not directly compatible; validation here is a
	// placeholder. If your Go port uses a Java-pattern date parser (e.g. a
	// library that translates patterns), validate with that.
	_, err := time.Parse(time.RFC3339, "")
	_ = err
	return nil
}
