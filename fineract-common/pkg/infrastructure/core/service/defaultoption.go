// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/DefaultOption.java
package service

// DefaultOption is implemented by enums that declare a default value.
type DefaultOption interface {
	IsDefault() bool
}

// DefaultOf returns the first option in opts that reports itself as default.
func DefaultOf(opts []DefaultOption) DefaultOption {
	for _, opt := range opts {
		if opt != nil && opt.IsDefault() {
			return opt
		}
	}
	return nil
}