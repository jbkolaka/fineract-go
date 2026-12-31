package data

// BaseEnumOptionData is an immutable data object representing a generic
// enumeration value.
type BaseEnumOptionData[T any] struct {
	IDValue    T      `json:"id"`
	CodeValue  string `json:"code"`
	ValueValue string `json:"value"`
}

// ID returns the id.
func (b *BaseEnumOptionData[T]) ID() T {
	if b == nil {
		var zero T
		return zero
	}
	return b.IDValue
}

// Code returns the code.
func (b *BaseEnumOptionData[T]) Code() string {
	if b == nil {
		return ""
	}
	return b.CodeValue
}

// Value returns the value.
func (b *BaseEnumOptionData[T]) Value() string {
	if b == nil {
		return ""
	}
	return b.ValueValue
}
