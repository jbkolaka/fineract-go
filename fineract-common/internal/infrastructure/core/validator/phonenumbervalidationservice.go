package validator

import (
	"regexp"
)

type FineractPhoneProperties struct {
	Regex string
}

type FineractProperties struct {
	Phone FineractPhoneProperties
}

type PhoneNumberValidationService struct {
	fineractProperties FineractProperties
}

func NewPhoneNumberValidationService(fineractProperties FineractProperties) *PhoneNumberValidationService {
	return &PhoneNumberValidationService{
		fineractProperties: fineractProperties,
	}
}

func (s *PhoneNumberValidationService) IsValid(phoneNumber string) bool {
	if phoneNumber == "" {
		return true
	}
	// Go's regexp does not implicitly anchor full-string matches like Java's Matcher.matches()
	re, err := regexp.Compile("^(?:" + s.GetRegex() + ")$")
	if err != nil {
		return false
	}
	return re.MatchString(phoneNumber)
}

func (s *PhoneNumberValidationService) GetRegex() string {
	return s.fineractProperties.Phone.Regex
}
