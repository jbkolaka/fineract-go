package serialization

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	core "github.com/jbkolaka/fineract-go/fineract-common/core"
)

// FromJSONHelper mirrors org.apache.fineract.infrastructure.core.serialization.FromJsonHelper.
type FromJSONHelper struct{}

func NewFromJSONHelper() *FromJSONHelper {
	return &FromJSONHelper{}
}

func (h *FromJSONHelper) Parse(jsonStr string) (any, error) {
	if strings.TrimSpace(jsonStr) == "" {
		return nil, fmt.Errorf("invalid JSON")
	}
	var v any
	if err := json.Unmarshal([]byte(jsonStr), &v); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	return v, nil
}

func (h *FromJSONHelper) CheckForUnsupportedParameters(target *map[string]interface{}, jsonStr string, supported map[string]struct{}) error {
	parsed, err := h.Parse(jsonStr)
	if err != nil {
		return err
	}
	m, ok := parsed.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid JSON object")
	}
	if target != nil {
		*target = m
	}
	var unsupported []string
	for k := range m {
		if _, ok := supported[k]; !ok {
			unsupported = append(unsupported, k)
		}
	}
	if len(unsupported) > 0 {
		sort.Strings(unsupported)
		return &core.UnsupportedParameterException{UnsupportedParameters: unsupported}
	}
	return nil
}

func asMap(element any) map[string]interface{} {
	if m, ok := element.(map[string]interface{}); ok {
		return m
	}
	return nil
}

func (h *FromJSONHelper) ParameterExists(name string, element any) bool {
	m := asMap(element)
	if m == nil {
		return false
	}
	v, ok := m[name]
	return ok && v != nil
}

func (h *FromJSONHelper) ExtractStringNamed(name string, element any) string {
	m := asMap(element)
	if m == nil {
		return ""
	}
	v, ok := m[name]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	return fmt.Sprint(v)
}

func (h *FromJSONHelper) ExtractIntegerSansLocaleNamed(name string, element any) int {
	m := asMap(element)
	if m == nil {
		return 0
	}
	v, ok := m[name]
	if !ok || v == nil {
		return 0
	}
	switch x := v.(type) {
	case float64:
		return int(x)
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(x))
		if err == nil {
			return n
		}
	}
	return 0
}

func (h *FromJSONHelper) ExtractBooleanNamed(name string, element any) bool {
	m := asMap(element)
	if m == nil {
		return false
	}
	v, ok := m[name]
	if !ok || v == nil {
		return false
	}
	switch x := v.(type) {
	case bool:
		return x
	case string:
		b, err := strconv.ParseBool(strings.TrimSpace(x))
		return err == nil && b
	default:
		return false
	}
}
