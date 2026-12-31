package validator

// Go does not have Java-style @interface annotations; struct tags (e.g., `validate:"valid_phone_number"`)
// registered with go-playground/validator are the standard idiomatic equivalent.
const (
	ValidPhoneNumberTag            = "valid_phone_number"
	DefaultValidPhoneNumberMessage = "{org.apache.fineract.organisation.staff.mobile-no.invalid}"
)

type ValidPhoneNumberConfig struct {
	Message string
	Groups  []string
	Payload []any
}

func NewValidPhoneNumberConfig() ValidPhoneNumberConfig {
	return ValidPhoneNumberConfig{
		Message: DefaultValidPhoneNumberMessage,
	}
}

// RegisterValidPhoneNumber registers the custom tag on a go-playground/validator instance
type FieldValue interface {
	String() string
}

type FieldLevel interface {
	Field() FieldValue
}

type Validate struct{}

func (v *Validate) RegisterValidation(tag string, fn func(FieldLevel) bool) error { return nil }

func RegisterValidPhoneNumber(validate *Validate, phoneValidator *PhoneNumberValidator) error {
	return validate.RegisterValidation(ValidPhoneNumberTag, phoneValidator.IsValid)
}
