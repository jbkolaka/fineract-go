package serialization

// JsonElement is the local counterpart of org.apache.fineract JsonElement.
// It wraps a parsed JSON value and exposes the Java-style accessors used by
// the configuration data validators.
type JsonElement struct {
	value any
}

// NewJsonElement wraps a parsed JSON value.
func NewJsonElement(value any) *JsonElement {
	return &JsonElement{value: value}
}

// ToAny returns the wrapped JSON value.
func (e *JsonElement) ToAny() any {
	if e == nil {
		return nil
	}
	return e.value
}

func (e *JsonElement) GetAsJSONObject() *JsonElement {
	if e == nil {
		return nil
	}
	if _, ok := e.value.(map[string]any); ok {
		return e
	}
	return nil
}

// Get returns the value of the given key, or nil.
func (e *JsonElement) Get(name string) *JsonElement {
	if e == nil {
		return nil
	}
	m, ok := e.value.(map[string]any)
	if !ok {
		return nil
	}
	v, ok := m[name]
	if !ok || v == nil {
		return nil
	}
	return NewJsonElement(v)
}

// IsJSONNull reports whether the wrapped value is JSON null.
func (e *JsonElement) IsJSONNull() bool {
	if e == nil {
		return true
	}
	_, ok := e.value.(map[string]any)
	return !ok && e.value == nil
}

// IsJSONPrimitive reports whether the wrapped value is not a JSON object.
func (e *JsonElement) IsJSONPrimitive() bool {
	if e == nil {
		return false
	}
	if _, ok := e.value.(map[string]any); ok {
		return false
	}
	return true
}

// IsBoolean reports whether the wrapped value is a JSON boolean.
func (e *JsonElement) IsBoolean() bool {
	if e == nil {
		return false
	}
	_, ok := e.value.(bool)
	return ok
}

// IsString reports whether the wrapped value is a JSON string.
func (e *JsonElement) IsString() bool {
	if e == nil {
		return false
	}
	_, ok := e.value.(string)
	return ok
}

// AsString returns the string value of a JSON string, or "".
func (e *JsonElement) AsString() string {
	if e == nil {
		return ""
	}
	if s, ok := e.value.(string); ok {
		return s
	}
	return ""
}

// String returns the string representation of the wrapped value.
func (e *JsonElement) String() string {
	return e.AsString()
}
