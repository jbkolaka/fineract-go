package legacy

// JacksonLocalDateArrayModule is the Jackson module for the legacy LocalDate
// array serialization.
//
// In Java this is a Jackson SimpleModule that installs the
// JacksonLocalDateBeanSerializerModifier (the per-property LocalDate
// string-vs-array format logic — see the earlier Jackson3WebFormatModule
// conversion). Go has no Jackson module system — this is the structural
// counterpart; the actual behavior is implemented by the MarshalJSON methods /
// wrapper types described in the modifier's conversion.
type JacksonLocalDateArrayModule struct{}

func NewJacksonLocalDateArrayModule() *JacksonLocalDateArrayModule {
	return &JacksonLocalDateArrayModule{}
}

// SerializerModifier returns the LocalDate bean serializer modifier.
func (m *JacksonLocalDateArrayModule) SerializerModifier() *JacksonLocalDateBeanSerializerModifier {
	return NewJacksonLocalDateBeanSerializerModifier()
}
