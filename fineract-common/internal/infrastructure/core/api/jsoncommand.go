package api

import (
	"encoding/json"
	"strconv"
	"strings"
)

// JsonCommand mirrors org.apache.fineract.infrastructure.core.api.JsonCommand.
type JsonCommand struct {
	raw       string
	values    map[string]any
	commandID *int64
	entityID  int64
}

func NewJsonCommand(raw string, commandID *int64, entityID int64) (*JsonCommand, error) {
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, err
	}
	m, _ := v.(map[string]any)
	return &JsonCommand{raw: raw, values: m, commandID: commandID, entityID: entityID}, nil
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

func (c *JsonCommand) IsChangeInIntegerSansLocaleParameterNamed(name string, existing *int) bool {
	if !c.HasParameter(name) {
		return false
	}
	v := c.IntegerValueSansLocaleOfParameterNamed(name)
	if v == nil && existing == nil {
		return false
	}
	if v == nil || existing == nil {
		return true
	}
	return *v != *existing
}

func (c *JsonCommand) IsChangeInStringParameterNamed(name string, existing *string) bool {
	if !c.HasParameter(name) {
		return false
	}
	v := c.StringValueOfParameterNamed(name)
	if v == nil && existing == nil {
		return false
	}
	if v == nil || existing == nil {
		return true
	}
	return *v != *existing
}
