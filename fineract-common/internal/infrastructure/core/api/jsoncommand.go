package api

import (
	"encoding/json"
	"strconv"
	"strings"
)

// JsonCommand mirrors org.apache.fineract.infrastructure.core.api.JsonCommand.
type JsonCommand struct {
	raw         string
	values      map[string]any
	commandID   *int64
	entityID    int64
	subentityID int64
}

func NewJsonCommand(raw string, commandID *int64, entityID int64, subentityID ...int64) (*JsonCommand, error) {
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, err
	}
	m, _ := v.(map[string]any)
	cmd := &JsonCommand{raw: raw, values: m, commandID: commandID, entityID: entityID}
	if len(subentityID) > 0 {
		cmd.subentityID = subentityID[0]
	}
	return cmd, nil
}

func (c *JsonCommand) JSON() string {
	if c == nil {
		return ""
	}
	return c.raw
}

func (c *JsonCommand) CommandID() *int64 {
	if c == nil {
		return nil
	}
	return c.commandID
}

func (c *JsonCommand) EntityID() int64 {
	if c == nil {
		return 0
	}
	return c.entityID
}

func (c *JsonCommand) SubentityID() int64 {
	if c == nil {
		return 0
	}
	return c.subentityID
}

func (c *JsonCommand) HasParameter(name string) bool {
	if c == nil || c.values == nil {
		return false
	}
	_, ok := c.values[name]
	return ok
}

func (c *JsonCommand) ParameterExists(name string) bool {
	return c.HasParameter(name)
}

func (c *JsonCommand) IntegerValueSansLocaleOfParameterNamed(name string) *int {
	if c == nil || c.values == nil {
		return nil
	}
	v, ok := c.values[name]
	if !ok || v == nil {
		return nil
	}
	var n int
	switch x := v.(type) {
	case float64:
		n = int(x)
	case json.Number:
		parsed, err := x.Int64()
		if err != nil {
			return nil
		}
		n = int(parsed)
	case int:
		n = x
	case int64:
		n = int(x)
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(x))
		if err != nil {
			return nil
		}
		n = parsed
	default:
		return nil
	}
	return &n
}

func (c *JsonCommand) StringValueOfParameterNamed(name string) *string {
	if c == nil || c.values == nil {
		return nil
	}
	v, ok := c.values[name]
	if !ok || v == nil {
		return nil
	}
	s, ok := v.(string)
	if !ok {
		return nil
	}
	s = strings.TrimSpace(s)
	return &s
}

func (c *JsonCommand) BooleanObjectValueOfParameterNamed(name string) *bool {
	if c == nil || c.values == nil {
		return nil
	}
	v, ok := c.values[name]
	if !ok || v == nil {
		return nil
	}
	switch x := v.(type) {
	case bool:
		return &x
	case string:
		if strings.TrimSpace(x) != "" {
			b, err := strconv.ParseBool(strings.TrimSpace(x))
			if err == nil {
				return &b
			}
		}
	}
	return nil
}

func (c *JsonCommand) BooleanPrimitiveValueOfParameterNamed(name string) bool {
	b := c.BooleanObjectValueOfParameterNamed(name)
	return b != nil && *b
}

func intPointerValue(existing any) (int, bool) {
	switch x := existing.(type) {
	case int:
		return x, true
	case *int:
		if x != nil {
			return *x, true
		}
	case int64:
		return int(x), true
	case *int64:
		if x != nil {
			return int(*x), true
		}
	}
	return 0, false
}

func stringPointerValue(existing any) (string, bool) {
	switch x := existing.(type) {
	case string:
		return x, true
	case *string:
		if x != nil {
			return *x, true
		}
	}
	return "", false
}

func (c *JsonCommand) IsChangeInIntegerSansLocaleParameterNamed(name string, existing any) bool {
	if !c.HasParameter(name) {
		return false
	}
	v := c.IntegerValueSansLocaleOfParameterNamed(name)
	old, oldOK := intPointerValue(existing)
	if v == nil && !oldOK {
		return false
	}
	if v == nil || !oldOK {
		return true
	}
	return *v != old
}

func (c *JsonCommand) IsChangeInStringParameterNamed(name string, existing any) bool {
	if !c.HasParameter(name) {
		return false
	}
	v := c.StringValueOfParameterNamed(name)
	old, oldOK := stringPointerValue(existing)
	if v == nil && !oldOK {
		return false
	}
	if v == nil || !oldOK {
		return true
	}
	return *v != old
}

func (c *JsonCommand) IsChangeInBooleanParameterNamed(name string, existing bool) bool {
	if !c.HasParameter(name) {
		return false
	}
	v := c.BooleanObjectValueOfParameterNamed(name)
	if v == nil {
		return existing
	}
	return *v != existing
}
