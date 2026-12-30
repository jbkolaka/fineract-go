package domain

// Code is the persistent entity for a code.
type Code struct {
	// ID and audit fields inherited from AbstractPersistableCustom<Long>
	ID            int64
	Name          *string
	SystemDefined bool
	Values        map[*CodeValue]struct{}
}

func NewCode() *Code {
	return &Code{Values: make(map[*CodeValue]struct{})}
}

func CodeCreateNew(name string) *Code {
	c := NewCode()
	c.SetName(&name)
	return c
}

func (c *Code) SetName(name *string) *Code {
	c.Name = name
	return c
}

func (c *Code) UpdateName(name *string) {
	c.Name = defaultIfEmpty(name, nil)
}

func (c *Code) Remove(codeValueToDelete *CodeValue) bool {
	if _, ok := c.Values[codeValueToDelete]; ok {
		delete(c.Values, codeValueToDelete)
		return true
	}
	return false
}

func defaultIfEmpty(value *string, defaultValue *string) *string {
	if value == nil || *value == "" {
		return defaultValue
	}
	return value
}
