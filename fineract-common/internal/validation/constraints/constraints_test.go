package constraints

import "testing"

func TestDateFormatValidator(t *testing.T) {
	validator := DateFormatValidator{}
	if !validator.IsValid(nil) || !validator.IsValid(stringPointer("  ")) {
		t.Fatal("blank date formats should be accepted")
	}
	for _, pattern := range []string{"dd MMMM yyyy", "yyyy-MM-dd", "dd/MM/yyyy", "MMM dd, yyyy"} {
		if !IsValidDateTimePattern(pattern) {
			t.Errorf("expected valid pattern %q", pattern)
		}
	}
	for _, pattern := range []string{"02 February 2026", "invalid", "dd bbb yyyy", "yyyy-MM-dd'"} {
		if IsValidDateTimePattern(pattern) {
			t.Errorf("expected invalid pattern %q", pattern)
		}
	}
}

func TestEnumValueValidator(t *testing.T) {
	validator := NewEnumValueValidator(EnumValue{Values: []string{"GET", "post"}})
	if validator.IsValid(nil) {
		t.Fatal("nil enum values must be rejected")
	}
	if !validator.IsValid(stringPointer("get")) || !validator.IsValid(stringPointer("POST")) {
		t.Fatal("enum values should be matched without case sensitivity")
	}
	if validator.IsValid(stringPointer("put")) {
		t.Fatal("unknown enum value was accepted")
	}
}

func TestLocalDateValidator(t *testing.T) {
	type dateRequest struct {
		Date   string `json:"date"`
		Format string `json:"format"`
		Locale string `json:"locale"`
	}
	validator := NewLocalDateValidator(LocalDate{DateField: "date", FormatField: "format", LocaleField: "locale"})
	valid, err := validator.Validate(dateRequest{Date: "12-05-2025", Format: "dd-MM-yyyy", Locale: "en"})
	if err != nil || !valid {
		t.Fatalf("expected valid date, got valid=%t err=%v", valid, err)
	}
	valid, err = validator.Validate(dateRequest{Date: "29-02-2025", Format: "dd-MM-yyyy", Locale: "en"})
	if err != nil || valid {
		t.Fatalf("expected invalid calendar date, got valid=%t err=%v", valid, err)
	}
	valid, err = validator.Validate(dateRequest{Date: "", Format: "", Locale: ""})
	if err != nil || valid {
		t.Fatalf("expected blank fields to be invalid, got valid=%t err=%v", valid, err)
	}
	_, err = NewLocalDateValidator(LocalDate{DateField: "missing"}).Validate(dateRequest{})
	if err == nil {
		t.Fatal("missing field configuration must return an error")
	}
}

func TestLocaleValidator(t *testing.T) {
	validator := LocaleValidator{}
	for _, locale := range []string{"en", "EN", "en-US", "en_US"} {
		if !validator.IsValid(stringPointer(locale)) {
			t.Errorf("expected locale %q to be supported", locale)
		}
	}
	for _, locale := range []string{"", "invalid-locale", "xx-YY", "random text", "123", "en-US-extra"} {
		if validator.IsValid(stringPointer(locale)) {
			t.Errorf("expected locale %q to be rejected", locale)
		}
	}
	if validator.IsValid(nil) {
		t.Fatal("nil locale must be rejected")
	}
}

func stringPointer(value string) *string { return &value }
