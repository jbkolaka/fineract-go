// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/StringUtil.java
package service

import "strings"

// StringUtil provides string utility helpers.
type StringUtil struct{}

// MaskValue masks all but the first and last characters of value.
func (StringUtil) MaskValue(value string, unmaskedLength ...int) string {
	n := 4
	if len(unmaskedLength) > 0 && unmaskedLength[0] > 0 {
		n = unmaskedLength[0]
	}
	if len(value) <= n {
		return "****"
	}
	return value[:1] + strings.Repeat("*", len(value)-1-n) + value[len(value)-n:]
}

// MaskValueDefault masks all but the first and last 4 characters.
func MaskValueDefault(value string) string {
	return StringUtil{}.MaskValue(value)
}

func MaskValueWithLength(value string, unmaskedLength int) string {
	return StringUtil{}.MaskValue(value, unmaskedLength)
}