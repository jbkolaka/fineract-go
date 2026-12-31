// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/MathUtil.java
package service

import "math"

// NullToZeroLong returns 0 for nil.
func NullToZeroLong(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}

// IsEmptyLong reports whether v is nil or zero.
func IsEmptyLong(v *int64) bool {
	return v == nil || *v == 0
}

// IsGreaterThanZeroLong reports whether v is non-nil and > 0.
func IsGreaterThanZeroLong(v *int64) bool {
	return v != nil && *v > 0
}

// IsLessThanZeroLong reports whether v is non-nil and < 0.
func IsLessThanZeroLong(v *int64) bool {
	return v != nil && *v < 0
}

// IsZeroLong reports whether v is non-nil and zero.
func IsZeroLong(v *int64) bool {
	return v != nil && *v == 0
}

// AbsLong returns the absolute value or 0 for nil.
func AbsLong(v *int64) int64 {
	if v == nil {
		return 0
	}
	if *v < 0 {
		return -*v
	}
	return *v
}

// AddLongs adds two longs, treating nil as 0.
func AddLongs(first, second *int64) int64 {
	a := int64(0)
	b := int64(0)
	if first != nil {
		a = *first
	}
	if second != nil {
		b = *second
	}
	return a + b
}

// SubtractLongs subtracts second from first, treating nil as 0.
func SubtractLongs(first, second *int64) int64 {
	a := int64(0)
	b := int64(0)
	if first != nil {
		a = *first
	}
	if second != nil {
		b = *second
	}
	return a - b
}

// MinLong returns the minimum of two longs.
func MinLong(first, second *int64) int64 {
	a := int64(0)
	b := int64(0)
	if first != nil {
		a = *first
	}
	if second != nil {
		b = *second
	}
	return int64(math.Min(float64(a), float64(b)))
}

// MaxLong returns the maximum of two longs.
func MaxLong(first, second *int64) int64 {
	a := int64(0)
	b := int64(0)
	if first != nil {
		a = *first
	}
	if second != nil {
		b = *second
	}
	return int64(math.Max(float64(a), float64(b)))
}