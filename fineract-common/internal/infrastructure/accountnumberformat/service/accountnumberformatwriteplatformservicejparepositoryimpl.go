package service

import (
	"log"
	"strings"

	accountnumberformatdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/data"
	accountnumberformatdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// AccountNumberFormatWritePlatformServiceJpaRepositoryImpl implements
// AccountNumberFormatWritePlatformService.
type AccountNumberFormatWritePlatformServiceJpaRepositoryImpl struct {
	accountNumberFormatRepository    accountnumberformatdomain.AccountNumberFormatRepositoryWrapper
	accountNumberFormatDataValidator *accountnumberformatdata.AccountNumberFormatDataValidator
}

func NewAccountNumberFormatWritePlatformServiceJpaRepositoryImpl(
	accountNumberFormatRepository accountnumberformatdomain.AccountNumberFormatRepositoryWrapper,
	accountNumberFormatDataValidator *accountnumberformatdata.AccountNumberFormatDataValidator,
) *AccountNumberFormatWritePlatformServiceJpaRepositoryImpl {
	return &AccountNumberFormatWritePlatformServiceJpaRepositoryImpl{
		accountNumberFormatRepository:    accountNumberFormatRepository,
		accountNumberFormatDataValidator: accountNumberFormatDataValidator,
	}
}

var _ AccountNumberFormatWritePlatformService = (*AccountNumberFormatWritePlatformServiceJpaRepositoryImpl)(nil)

func (s *AccountNumberFormatWritePlatformServiceJpaRepositoryImpl) CreateAccountNumberFormat(command *api.JsonCommand) (*coredata.CommandProcessingResult, error) {
	if err := s.accountNumberFormatDataValidator.ValidateForCreate(command.JSON()); err != nil {
		return nil, err
	}

	accountTypeIDValue := command.IntegerValueSansLocaleOfParameterNamed(AccountTypeParamName)
	accountTypeID := 0
	if accountTypeIDValue != nil {
		accountTypeID = *accountTypeIDValue
	}
	entityAccountType := accountnumberformatdomain.EntityAccountTypeFromInt(accountTypeID)

	prefixTypeID := command.IntegerValueSansLocaleOfParameterNamed(PrefixTypeParamName)
	var accountNumberPrefixType *accountnumberformatdomain.AccountNumberPrefixType
	if prefixTypeID != nil {
		accountNumberPrefixType = accountnumberformatdomain.AccountNumberPrefixTypeFromInt(*prefixTypeID)
	}

	prefixCharacter := command.StringValueOfParameterNamed(PrefixCharacterParamName)

	accountNumberFormat := accountnumberformatdomain.NewAccountNumberFormat(entityAccountType, accountNumberPrefixType, prefixCharacter)
	if err := s.accountNumberFormatRepository.SaveAndFlush(accountNumberFormat); err != nil {
		return nil, err
	}

	return coredata.NewCommandProcessingResultBuilder().
		WithEntityID(&accountNumberFormat.ID).
		Build(), nil
}

func (s *AccountNumberFormatWritePlatformServiceJpaRepositoryImpl) UpdateAccountNumberFormat(accountNumberFormatID int64, command *api.JsonCommand) (*coredata.CommandProcessingResult, error) {
	accountNumberFormatForUpdate, err := s.accountNumberFormatRepository.FindOneWithNotFoundDetection(accountNumberFormatID)
	if err != nil {
		return nil, err
	}
	accountType := accountNumberFormatForUpdate.AccountType()

	if err := s.accountNumberFormatDataValidator.ValidateForUpdate(command.JSON(), accountType); err != nil {
		return nil, err
	}

	actualChanges := make(map[string]interface{}, 9)

	if command.IsChangeInIntegerSansLocaleParameterNamed(PrefixTypeParamName,
		accountNumberFormatForUpdate.PrefixEnumValue()) {
		newValue := command.IntegerValueSansLocaleOfParameterNamed(PrefixTypeParamName)
		accountNumberPrefixType := accountnumberformatdomain.AccountNumberPrefixTypeFromInt(*newValue)
		actualChanges[PrefixTypeParamName] = accountNumberPrefixType
		accountNumberFormatForUpdate.SetPrefix(*accountNumberPrefixType)
	}

	if command.IsChangeInStringParameterNamed(PrefixCharacterParamName,
		accountNumberFormatForUpdate.PrefixCharacterValue()) {
		newValue := command.StringValueOfParameterNamed(PrefixCharacterParamName)
		actualChanges[PrefixCharacterParamName] = newValue
		accountNumberFormatForUpdate.SetPrefixCharacter(newValue)
	}

	if len(actualChanges) > 0 {
		if err := s.accountNumberFormatRepository.SaveAndFlush(accountNumberFormatForUpdate); err != nil {
			return nil, err
		}
	}

	return coredata.NewCommandProcessingResultBuilder().
		WithCommandID(command.CommandID()).
		WithEntityID(&accountNumberFormatID).
		With(actualChanges).
		Build(), nil
}

func (s *AccountNumberFormatWritePlatformServiceJpaRepositoryImpl) DeleteAccountNumberFormat(accountNumberFormatID int64) (*coredata.CommandProcessingResult, error) {
	accountNumberFormat, err := s.accountNumberFormatRepository.FindOneWithNotFoundDetection(accountNumberFormatID)
	if err != nil {
		return nil, err
	}
	if err := s.accountNumberFormatRepository.Delete(accountNumberFormat); err != nil {
		return nil, err
	}

	return coredata.NewCommandProcessingResultBuilder().
		WithEntityID(&accountNumberFormatID).
		Build(), nil
}

// handleDataIntegrityIssues is guaranteed to throw an exception no matter what
// the data integrity issue is.
func (s *AccountNumberFormatWritePlatformServiceJpaRepositoryImpl) handleDataIntegrityIssues(command *api.JsonCommand, realCause error, dve error) error {
	if realCause != nil && strings.Contains(realCause.Error(), AccountTypeUniqueConstraintName) {
		accountTypeIDValue := command.IntegerValueSansLocaleOfParameterNamed(AccountTypeParamName)
		accountTypeID := 0
		if accountTypeIDValue != nil {
			accountTypeID = *accountTypeIDValue
		}
		entityAccountType := accountnumberformatdomain.EntityAccountTypeFromInt(accountTypeID)
		return coreexception.NewPlatformDataIntegrityException(
			ExceptionDuplicateAccountType,
			"Account Format preferences for Account type `"+entityAccountType.Code()+"` already exists",
			"externalId",
			entityAccountType.Value(), entityAccountType.Code(),
		)
	}
	log.Printf("error: Error occurred. %v", dve)
	return coreexception.ErrorHandlerGetMappable(dve, "error.msg.account.number.format.unknown.data.integrity.issue",
		"Unknown data integrity issue with resource.")
}
