// Package serialization mirrors org.apache.fineract.infrastructure.core.serialization.
package serialization

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	core "github.com/jbkolaka/fineract-go/fineract-common/core"
)

// FromJSONHelper mirrors org.apache.fineract.infrastructure.core.serialization.FromJsonHelper.
type FromJSONHelper struct{}

func NewFromJSONHelper() *FromJSONHelper {
	return &FromJSONHelper{}
}

// parseToAny unmarshals a JSON string into any.
func (h *FromJSONHelper) parseToAny(jsonStr string) (any, error) {
	if strings.TrimSpace(jsonStr) == "" {
		return nil, fmt.Errorf("invalid JSON")
	}
	var v any
	if err := json.Unmarshal([]byte(jsonStr), &v); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	return v, nil
}

func (h *FromJSONHelper) Parse(jsonStr string) (any, error) {
	v, err := h.parseToAny(jsonStr)
	if err != nil {
		return nil, err
	}
	if m, ok := v.(map[string]any); ok {
		return NewJsonElement(m), nil
	}
	return v, nil
}

// elementMap unwraps a JsonElement (or a plain map) into a map.
func elementMap(element any) (map[string]any, bool) {
	switch e := element.(type) {
	case *JsonElement:
		if m, ok := e.ToAny().(map[string]any); ok {
			return m, true
		}
	case map[string]any:
		return e, true
	}
	return nil, false
}

func (h *FromJSONHelper) CheckForUnsupportedParameters(target *map[string]interface{}, jsonStr string, supported map[string]struct{}) error {
	v, err := h.Parse(jsonStr)
	if err != nil {
		return err
	}
	m, ok := elementMap(v)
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

func (h *FromJSONHelper) ParameterExists(name string, element any) bool {
	m, ok := elementMap(element)
	if !ok {
		return false
	}
	v, ok := m[name]
	return ok && v != nil
}

func (h *FromJSONHelper) ExtractStringNamed(name string, element any) string {
	m, ok := elementMap(element)
	if !ok {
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
	v, ok := elementValue(name, element)
	if !ok {
		return 0
	}
	switch x := v.(type) {
	case float64:
		return int(x)
	case int:
		return x
	case int64:
		return int(x)
	case json.Number:
		parsed, err := x.Int64()
		if err != nil {
			return 0
		}
		return int(parsed)
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(x))
		if err == nil {
			return n
		}
	}
	return 0
}

func elementValue(name string, element any) (any, bool) {
	m, ok := elementMap(element)
	if !ok {
		return nil, false
	}
	v, ok := m[name]
	if !ok || v == nil {
		return nil, false
	}
	return v, true
}

func (h *FromJSONHelper) ExtractLongNamed(name string, element any) int64 {
	v, ok := elementValue(name, element)
	if !ok || v == nil {
		return 0
	}
	switch x := v.(type) {
	case float64:
		return int64(x)
	case int:
		return int64(x)
	case int64:
		return x
	case json.Number:
		parsed, err := x.Int64()
		if err != nil {
			return 0
		}
		return parsed
	case string:
		n, err := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		if err != nil {
			return 0
		}
		return n
	}
	return 0
}

func (h *FromJSONHelper) ExtractLocalDateNamed(name string, element any) *time.Time {
	v, ok := elementValue(name, element)
	if !ok || v == nil {
		return nil
	}
	switch x := v.(type) {
	case time.Time:
		t := x
		return &t
	case string:
		for _, layout := range []string{time.RFC3339, "2000-01-01", "01/01/2000", "yyyy-MM-dd"} {
			if t, err := time.Parse(layout, strings.TrimSpace(x)); err == nil {
				return &t
			}
		}
	}
	return nil
}

func (h *FromJSONHelper) ExtractBooleanNamed(name string, element any) bool {
	v, ok := elementValue(name, element)
	if !ok || v == nil {
		return false
	}
	switch x := v.(type) {
	case bool:
		return x
	case string:
		b, err := strconv.ParseBool(strings.TrimSpace(x))
		return err == nil && b
	}
	return false
}

// ExtractDataMap extracts the JSON object.
func (h *FromJSONHelper) ExtractDataMap(jsonStr string) (map[string]interface{}, error) {
	v, err := h.Parse(jsonStr)
	if err != nil {
		return nil, err
	}
	m, ok := elementMap(v)
	if !ok {
		return nil, fmt.Errorf("invalid JSON object")
	}
	return m, nil
}

// FromJSON deserializes a JSON string into dest.
func (h *FromJSONHelper) FromJSON(jsonStr string, dest any) error {
	v, err := h.Parse(jsonStr)
	if err != nil {
		return err
	}
	if m, ok := elementMap(v); ok {
		data, err := json.Marshal(m)
		if err != nil {
			return err
		}
		return json.Unmarshal(data, dest)
	}
	return fmt.Errorf("invalid JSON object")
}
