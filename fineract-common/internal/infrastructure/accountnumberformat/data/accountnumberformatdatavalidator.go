package data

import (
	"strings"

	accountnumberformatdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/domain"
	accountnumberformatservice "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/service"
	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
)

// AccountNumberFormatDataValidator validates account number format requests.
type AccountNumberFormatDataValidator struct {
	fromAPIJSONHelper *serialization.FromJSONHelper
}

var (
	accountNumberFormatCreateRequestDataParameters = map[string]struct{}{
		accountnumberformatservice.AccountTypeParamName:     {},
		accountnumberformatservice.PrefixTypeParamName:      {},
		accountnumberformatservice.PrefixCharacterParamName: {},
	}

	accountNumberFormatUpdateRequestDataParameters = map[string]struct{}{
		accountnumberformatservice.PrefixTypeParamName:      {},
		accountnumberformatservice.PrefixCharacterParamName: {},
	}
)

func NewAccountNumberFormatDataValidator(fromAPIJSONHelper *serialization.FromJSONHelper) *AccountNumberFormatDataValidator {
	return &AccountNumberFormatDataValidator{fromAPIJSONHelper: fromAPIJSONHelper}
}

func (v *AccountNumberFormatDataValidator) ValidateForCreate(json string) error {
	if strings.TrimSpace(json) == "" {
		return coreexception.NewInvalidJSONException()
	}
	var typeOfMap map[string]interface{}
	if err := v.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, json, accountNumberFormatCreateRequestDataParameters); err != nil {
		return err
	}
	element, err := v.fromAPIJSONHelper.Parse(json)
	if err != nil {
		return err
	}
	var dataValidationErrors []*coredata.APIParameterError

	baseDataValidator := coredata.NewDataValidatorBuilder(&dataValidationErrors).
		Resource(accountnumberformatservice.EntityName)

	accountType := v.fromAPIJSONHelper.ExtractIntegerSansLocaleNamed(accountnumberformatservice.AccountTypeParamName, element)
	baseDataValidator.Reset().Parameter(accountnumberformatservice.AccountTypeParamName).Value(accountType).NotNull().
		IntegerGreaterThanZero().InMinMaxRange(accountnumberformatdomain.EntityAccountTypeMinValue(), accountnumberformatdomain.EntityAccountTypeMaxValue())

	if v.fromAPIJSONHelper.ParameterExists(accountnumberformatservice.PrefixTypeParamName, element) {
		prefixType := v.fromAPIJSONHelper.ExtractIntegerSansLocaleNamed(accountnumberformatservice.PrefixTypeParamName, element)
		dataValidatorForValidatingPrefixType := baseDataValidator.Reset().
			Parameter(accountnumberformatservice.PrefixTypeParamName).Value(prefixType).NotNull().IntegerGreaterThanZero()

		if prefixType == accountnumberformatdomain.AccountNumberPrefixTypePrefixShortName.Value() {
			prefixCharacter := v.fromAPIJSONHelper.ExtractStringNamed(accountnumberformatservice.PrefixCharacterParamName, element)

			baseDataValidator.Reset().Parameter(accountnumberformatservice.PrefixCharacterParamName).Value(prefixCharacter).
				NotBlank()
		}

		// Permitted values for prefix type vary based on the actual selected
		// accountType; carry out this validation only if data validation errors
		// do not exist for both entity type and prefix type.
		areAccountTypeAndPrefixTypeValid := true
		for _, apiParameterError := range dataValidationErrors {
			if strings.EqualFold(apiParameterError.ParameterName, accountnumberformatservice.AccountTypeParamName) ||
				strings.EqualFold(apiParameterError.ParameterName, accountnumberformatservice.PrefixTypeParamName) {
				areAccountTypeAndPrefixTypeValid = false
			}
		}

		if areAccountTypeAndPrefixTypeValid {
			entityAccountType := accountnumberformatdomain.EntityAccountTypeFromInt(accountType)
			validAccountNumberPrefixes := v.DetermineValidAccountNumberPrefixes(entityAccountType)
			dataValidatorForValidatingPrefixType.IsOneOfTheseValues(validAccountNumberPrefixes)
		}
	}

	return throwExceptionIfValidationWarningsExist(dataValidationErrors)
}

func (v *AccountNumberFormatDataValidator) DetermineValidAccountNumberPrefixes(entityAccountType accountnumberformatdomain.EntityAccountType) map[int]struct{} {
	var validAccountNumberPrefixes []accountnumberformatdomain.AccountNumberPrefixType

	switch entityAccountType {
	case accountnumberformatdomain.EntityAccountTypeClient:
		validAccountNumberPrefixes = accountnumberformatdomain.AccountNumberPrefixesForClientAccounts
	case accountnumberformatdomain.EntityAccountTypeLoan:
		validAccountNumberPrefixes = accountnumberformatdomain.AccountNumberPrefixesForLoanAccounts
	case accountnumberformatdomain.EntityAccountTypeSavings:
		validAccountNumberPrefixes = accountnumberformatdomain.AccountNumberPrefixesForSavingsAccounts
	case accountnumberformatdomain.EntityAccountTypeCenter:
		validAccountNumberPrefixes = accountnumberformatdomain.AccountNumberPrefixesForCenters
	case accountnumberformatdomain.EntityAccountTypeGroup:
		validAccountNumberPrefixes = accountnumberformatdomain.AccountNumberPrefixesForGroups
	case accountnumberformatdomain.EntityAccountTypeShares:
		validAccountNumberPrefixes = nil
	case accountnumberformatdomain.EntityAccountTypeWorkingCapitalLoan:
		validAccountNumberPrefixes = accountnumberformatdomain.AccountNumberPrefixesForWorkingCapitalLoanAccounts
	}

	validAccountNumberPrefixValues := make(map[int]struct{})
	for _, validAccountNumberPrefix := range validAccountNumberPrefixes {
		validAccountNumberPrefixValues[validAccountNumberPrefix.Value()] = struct{}{}
	}
	return validAccountNumberPrefixValues
}

func (v *AccountNumberFormatDataValidator) ValidateForUpdate(json string, entityAccountType accountnumberformatdomain.EntityAccountType) error {
	if strings.TrimSpace(json) == "" {
		return coreexception.NewInvalidJSONException()
	}

	var typeOfMap map[string]interface{}
	if err := v.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, json, accountNumberFormatUpdateRequestDataParameters); err != nil {
		return err
	}
	element, err := v.fromAPIJSONHelper.Parse(json)
	if err != nil {
		return err
	}

	var dataValidationErrors []*coredata.APIParameterError

	baseDataValidator := coredata.NewDataValidatorBuilder(&dataValidationErrors).
		Resource(accountnumberformatservice.EntityName)

	atLeastOneParameterPassedForUpdate := false
	if v.fromAPIJSONHelper.ParameterExists(accountnumberformatservice.PrefixTypeParamName, element) {
		atLeastOneParameterPassedForUpdate = true
		validAccountNumberPrefixes := v.DetermineValidAccountNumberPrefixes(entityAccountType)
		prefixType := v.fromAPIJSONHelper.ExtractIntegerSansLocaleNamed(accountnumberformatservice.PrefixTypeParamName, element)
		baseDataValidator.Reset().Parameter(accountnumberformatservice.PrefixTypeParamName).Value(prefixType).NotNull().
			IntegerGreaterThanZero().IsOneOfTheseValues(validAccountNumberPrefixes)
	}

	if !atLeastOneParameterPassedForUpdate {
		var forceError *interface{}
		baseDataValidator.Reset().AnyOfNotNull(forceError)
	}

	return throwExceptionIfValidationWarningsExist(dataValidationErrors)
}

func throwExceptionIfValidationWarningsExist(dataValidationErrors []*coredata.APIParameterError) error {
	if len(dataValidationErrors) > 0 {
		return coreexception.NewPlatformAPIDataValidationException(dataValidationErrors)
	}
	return nil
}
