package validator

type PhoneNumberValidator struct {
	phoneNumberValidationService *PhoneNumberValidationService
}

func NewPhoneNumberValidator(phoneNumberValidationService *PhoneNumberValidationService) *PhoneNumberValidator {
	return &PhoneNumberValidator{
		phoneNumberValidationService: phoneNumberValidationService,
	}
}

// IsValid implements validator.Func for struct tag validation (equivalent to ConstraintValidator.isValid)
func (v *PhoneNumberValidator) IsValid(fl FieldLevel) bool {
	return v.phoneNumberValidationService.IsValid(fl.Field().String())
}
