package service

import (
	"errors"
	"math/big"
	"testing"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/portfolio/common/domain"
)

func TestDropdownOptionValues(t *testing.T) {
	service := NewDropdownReadPlatformService()
	frequencies := service.RetrievePeriodFrequencyTypeOptions()
	if len(frequencies) != 5 || frequencies[0].Code != "frequencyperiodFrequencyType.days" ||
		frequencies[4].Code != domain.PeriodFrequencyInvalid.Code() {
		t.Fatalf("unexpected frequency options: %#v", frequencies)
	}
	if got := service.RetrieveConditionTypeOptions(); len(got) != 4 || got[0].Value != "equal" {
		t.Fatalf("unexpected condition options: %#v", got)
	}
	if got := service.RetrieveDaysInMonthTypeOptions(); len(got) != 2 || got[1].ID != 30 {
		t.Fatalf("unexpected days-in-month options: %#v", got)
	}
	if got := service.RetrieveDaysInYearTypeOptions(); len(got) != 4 || got[3].ID != 365 {
		t.Fatalf("unexpected days-in-year options: %#v", got)
	}
}

func TestValidateOrThrow(t *testing.T) {
	err := ValidateOrThrow("sample", func(builder *core.DataValidatorBuilder) {
		builder.Parameter("name").Value("").NotBlank()
	})
	var validationErr *core.PlatformApiDataValidationException
	if !errors.As(err, &validationErr) || len(validationErr.Errors) != 1 {
		t.Fatalf("expected one platform validation error, got %v", err)
	}
	if err := ValidateOrThrow("sample", func(*core.DataValidatorBuilder) {}); err != nil {
		t.Fatalf("valid input returned an error: %v", err)
	}
	domainErr := ValidateOrThrowDomainViolation("sample", func(builder *core.DataValidatorBuilder) {
		builder.Parameter("name").Value("").NotBlank()
	})
	var ruleErr *core.PlatformDomainRuleException
	if !errors.As(domainErr, &ruleErr) {
		t.Fatalf("expected a domain-rule error, got %v", domainErr)
	}
}

func TestIsBigDecimalChangedComparesNumerically(t *testing.T) {
	a, ok := new(big.Rat).SetString("1.00")
	if !ok {
		t.Fatal("failed to parse test value")
	}
	b, ok := new(big.Rat).SetString("1")
	if !ok {
		t.Fatal("failed to parse test value")
	}
	if IsBigDecimalChanged(a, b) {
		t.Fatal("numerically equal decimals must not be considered changed")
	}
	if !IsBigDecimalChanged(nil, b) || !IsBigDecimalChanged(a, nil) {
		t.Fatal("nil/non-nil values must be considered changed")
	}
	var typedNil *string
	if IsChanged(typedNil, nil) {
		t.Fatal("typed nil pointers must be treated as nil")
	}
}

func TestTermFrequencyTypeInvalidFallback(t *testing.T) {
	option := TermFrequencyTypeFromInt(999, "frequency")
	if option.ID != int64(domain.PeriodFrequencyInvalid) ||
		option.Code != domain.PeriodFrequencyInvalid.Code() || option.Value != "Invalid" {
		t.Fatalf("unexpected invalid option: %#v", option)
	}
}
