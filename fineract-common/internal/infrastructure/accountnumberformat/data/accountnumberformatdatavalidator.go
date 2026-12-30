package data

import (
	"strings"

	accountnumberformatdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/domain"
	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
)

const (
	accountTypeParamName     = "accountType"
	prefixTypeParamName      = "prefixType"
	prefixCharacterParamName = "prefixCharacter"
	entityName               = "accountNumberFormat"
)

// AccountNumberFormatDataValidator validates account number format requests.
type AccountNumberFormatDataValidator struct {
	fromAPIJSONHelper *serialization.FromJSONHelper
}

var (
	accountNumberFormatCreateRequestDataParameters = map[string]struct{}{
		accountTypeParamName:     {},
		prefixTypeParamName:      {},
		prefixCharacterParamName: {},
	}

	accountNumberFormatUpdateRequestDataParameters = map[string]struct{}{
		prefixTypeParamName:      {},
		prefixCharacterParamName: {},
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
		Resource(entityName)

	accountType := v.fromAPIJSONHelper.ExtractIntegerSansLocaleNamed(accountTypeParamName, element)
	baseDataValidator.Reset().Parameter(accountTypeParamName).Value(accountType).NotNull().
		IntegerGreaterThanZero().InMinMaxRange(accountnumberformatdomain.EntityAccountTypeMinValue(), accountnumberformatdomain.EntityAccountTypeMaxValue())

	if v.fromAPIJSONHelper.ParameterExists(prefixTypeParamName, element) {
		prefixType := v.fromAPIJSONHelper.ExtractIntegerSansLocaleNamed(prefixTypeParamName, element)
		dataValidatorForValidatingPrefixType := baseDataValidator.Reset().
			Parameter(prefixTypeParamName).Value(prefixType).NotNull().IntegerGreaterThanZero()

		if prefixType == accountnumberformatdomain.AccountNumberPrefixTypePrefixShortName.Value() {
			prefixCharacter := v.fromAPIJSONHelper.ExtractStringNamed(prefixCharacterParamName, element)

			baseDataValidator.Reset().Parameter(prefixCharacterParamName).Value(prefixCharacter).
				NotBlank()
		}

		// Permitted values for prefix type vary based on the actual selected
		// accountType; carry out this validation only if data validation errors
		// do not exist for both entity type and prefix type.
		areAccountTypeAndPrefixTypeValid := true
		for _, apiParameterError := range dataValidationErrors {
			if strings.EqualFold(apiParameterError.ParameterName, accountTypeParamName) ||
				strings.EqualFold(apiParameterError.ParameterName, prefixTypeParamName) {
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
		Resource(entityName)

	atLeastOneParameterPassedForUpdate := false
	if v.fromAPIJSONHelper.ParameterExists(prefixTypeParamName, element) {
		atLeastOneParameterPassedForUpdate = true
		validAccountNumberPrefixes := v.DetermineValidAccountNumberPrefixes(entityAccountType)
		prefixType := v.fromAPIJSONHelper.ExtractIntegerSansLocaleNamed(prefixTypeParamName, element)
		baseDataValidator.Reset().Parameter(prefixTypeParamName).Value(prefixType).NotNull().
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
