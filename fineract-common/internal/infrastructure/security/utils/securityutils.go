package utils

import "strings"

// EscapeLogMDCParameter escapes a value before it is stored in the logging MDC.
// Line breaks are replaced so that a request header cannot forge log lines.
func EscapeLogMDCParameter(value string) string {
	replacer := strings.NewReplacer("\r", " ", "\n", " ")
	return replacer.Replace(value)
}
