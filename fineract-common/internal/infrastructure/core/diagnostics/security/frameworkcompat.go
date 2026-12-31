package diagnosticssecurity

type Filter interface {
	Name() string
}

type SecurityFilterChain interface {
	String() string
}

type DefaultSecurityFilterChain struct{}
func (d *DefaultSecurityFilterChain) RequestMatcher() interface{} { return nil }
func (d *DefaultSecurityFilterChain) Filters() []Filter { return nil }
func (d *DefaultSecurityFilterChain) String() string { return "" }
