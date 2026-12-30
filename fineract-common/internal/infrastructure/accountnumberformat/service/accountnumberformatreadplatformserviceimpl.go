package service

import (
	accountnumberformatdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/data"
	accountnumberformatdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/domain"
	accountnumberformatexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/exception"
	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	q "github.com/jbkolaka/fineract-go/fineract-common/query"
)

// AccountNumberFormatReadPlatformServiceImpl implements
// AccountNumberFormatReadPlatformService using QueryDSL.
type AccountNumberFormatReadPlatformServiceImpl struct {
	queryFactory *q.SQLQueryFactory
}

func NewAccountNumberFormatReadPlatformServiceImpl(queryFactory *q.SQLQueryFactory) *AccountNumberFormatReadPlatformServiceImpl {
	return &AccountNumberFormatReadPlatformServiceImpl{queryFactory: queryFactory}
}

var _ AccountNumberFormatReadPlatformService = (*AccountNumberFormatReadPlatformServiceImpl)(nil)

func toAccountNumberFormatData(id int64, accountTypeEnum int, prefixTypeEnum *int, prefixCharacter *string) *accountnumberformatdata.AccountNumberFormatData {
	accountNumberType := accountnumberformatdomain.EntityAccountTypeAsEnumOptionData(accountTypeEnum)
	var prefixType *coredata.EnumOptionData
	if prefixTypeEnum != nil {
		prefixType = accountnumberformatdomain.AccountNumberPrefixTypeAsEnumOptionData(*prefixTypeEnum)
	}
	return accountnumberformatdata.NewAccountNumberFormatData(&id, accountNumberType, prefixType, prefixCharacter)
}

func (s *AccountNumberFormatReadPlatformServiceImpl) GetAllAccountNumberFormats() ([]*accountnumberformatdata.AccountNumberFormatData, error) {
	rows, err := s.queryFactory.
		Select(q.CAccountNumberFormat.ID, q.CAccountNumberFormat.AccountTypeEnum, q.CAccountNumberFormat.PrefixTypeEnum,
			q.CAccountNumberFormat.PrefixCharacter).
		From(q.CAccountNumberFormat).
		Fetch()
	if err != nil {
		return nil, err
	}
	result := make([]*accountnumberformatdata.AccountNumberFormatData, 0, len(rows))
	for _, row := range rows {
		id, _ := row.Get(q.CAccountNumberFormat.ID).(int64)
		accountType, _ := row.Get(q.CAccountNumberFormat.AccountTypeEnum).(int)
		var prefixType *int
		if v := row.Get(q.CAccountNumberFormat.PrefixTypeEnum); v != nil {
			prefixType, _ = v.(*int)
		}
		var prefixCharacter *string
		if v := row.Get(q.CAccountNumberFormat.PrefixCharacter); v != nil {
			prefixCharacter, _ = v.(*string)
		}
		result = append(result, toAccountNumberFormatData(id, accountType, prefixType, prefixCharacter))
	}
	return result, nil
}

func (s *AccountNumberFormatReadPlatformServiceImpl) GetAccountNumberFormat(id int64) (*accountnumberformatdata.AccountNumberFormatData, error) {
	if id == 0 {
		return nil, accountnumberformatexception.NewAccountNumberFormatNotFoundException(id)
	}

	row, err := s.queryFactory.
		Select(q.CAccountNumberFormat.ID, q.CAccountNumberFormat.AccountTypeEnum, q.CAccountNumberFormat.PrefixTypeEnum,
			q.CAccountNumberFormat.PrefixCharacter).
		From(q.CAccountNumberFormat).
		Where(q.CAccountNumberFormat.ID.Eq(id)).
		FetchOne()
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, accountnumberformatexception.NewAccountNumberFormatNotFoundException(id)
	}

	idValue, _ := row.Get(q.CAccountNumberFormat.ID).(int64)
	accountType, _ := row.Get(q.CAccountNumberFormat.AccountTypeEnum).(int)
	var prefixType *int
	if v := row.Get(q.CAccountNumberFormat.PrefixTypeEnum); v != nil {
		prefixType, _ = v.(*int)
	}
	var prefixCharacter *string
	if v := row.Get(q.CAccountNumberFormat.PrefixCharacter); v != nil {
		prefixCharacter, _ = v.(*string)
	}
	return toAccountNumberFormatData(idValue, accountType, prefixType, prefixCharacter), nil
}

func (s *AccountNumberFormatReadPlatformServiceImpl) RetrieveTemplate(entityAccountTypeForTemplate *accountnumberformatdomain.EntityAccountType) (*accountnumberformatdata.AccountNumberFormatData, error) {
	entityAccountTypeOptions := accountnumberformatdomain.EntityAccountTypeAsEnumOptionDataList(
		accountnumberformatdomain.AllEntityAccountTypes())

	accountNumberPrefixTypeOptions := make(map[string][]*coredata.EnumOptionData)
	// If an Account type is passed in, return prefixes only for the passed-in
	// account type, else return all allowed prefixes keyed by all possible
	// entity type.
	if entityAccountTypeForTemplate != nil {
		determinePrefixTypesForAccounts(accountNumberPrefixTypeOptions, *entityAccountTypeForTemplate)
	} else {
		for _, entityAccountType := range accountnumberformatdomain.AllEntityAccountTypes() {
			determinePrefixTypesForAccounts(accountNumberPrefixTypeOptions, entityAccountType)
		}
	}
	return accountnumberformatdata.NewAccountNumberFormatDataTemplate(entityAccountTypeOptions, accountNumberPrefixTypeOptions), nil
}

func determinePrefixTypesForAccounts(accountNumberPrefixTypeOptions map[string][]*coredata.EnumOptionData, entityAccountType accountnumberformatdomain.EntityAccountType) {
	var accountNumberPrefixTypes []accountnumberformatdomain.AccountNumberPrefixType
	switch entityAccountType {
	case accountnumberformatdomain.EntityAccountTypeClient:
		accountNumberPrefixTypes = accountnumberformatdomain.AccountNumberPrefixesForClientAccounts
	case accountnumberformatdomain.EntityAccountTypeLoan:
		accountNumberPrefixTypes = accountnumberformatdomain.AccountNumberPrefixesForLoanAccounts
	case accountnumberformatdomain.EntityAccountTypeSavings:
		accountNumberPrefixTypes = accountnumberformatdomain.AccountNumberPrefixesForSavingsAccounts
	case accountnumberformatdomain.EntityAccountTypeCenter:
		accountNumberPrefixTypes = accountnumberformatdomain.AccountNumberPrefixesForCenters
	case accountnumberformatdomain.EntityAccountTypeGroup:
		accountNumberPrefixTypes = accountnumberformatdomain.AccountNumberPrefixesForGroups
	case accountnumberformatdomain.EntityAccountTypeShares:
		// SHARES has no prefix
	case accountnumberformatdomain.EntityAccountTypeWorkingCapitalLoan:
		accountNumberPrefixTypes = accountnumberformatdomain.AccountNumberPrefixesForWorkingCapitalLoanAccounts
	}

	accountNumberPrefixTypeOptions[entityAccountType.Code()] =
		accountnumberformatdomain.AccountNumberPrefixTypeAsEnumOptionDataList(accountNumberPrefixTypes)
}
