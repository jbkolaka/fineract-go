package domain

import "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"

// AccountNumberPrefixType represents the prefix type for an account number format.
type AccountNumberPrefixType struct {
	value int
	code  string
}

var (
	AccountNumberPrefixTypeOfficeName              = AccountNumberPrefixType{value: 1, code: "accountNumberPrefixType.officeName"}
	AccountNumberPrefixTypeClientType              = AccountNumberPrefixType{value: 101, code: "accountNumberPrefixType.clientType"}
	AccountNumberPrefixTypeLoanProductShortName    = AccountNumberPrefixType{value: 201, code: "accountNumberPrefixType.loanProductShortName"}
	AccountNumberPrefixTypeSavingsProductShortName = AccountNumberPrefixType{value: 301, code: "accountNumberPrefixType.savingsProductShortName"}
	AccountNumberPrefixTypePrefixShortName         = AccountNumberPrefixType{value: 401, code: "accountNumberPrefixType.prefixShortName"}
)

var allAccountNumberPrefixTypes = []AccountNumberPrefixType{
	AccountNumberPrefixTypeOfficeName,
	AccountNumberPrefixTypeClientType,
	AccountNumberPrefixTypeLoanProductShortName,
	AccountNumberPrefixTypeSavingsProductShortName,
	AccountNumberPrefixTypePrefixShortName,
}

func (t AccountNumberPrefixType) Value() int {
	return t.value
}

func (t AccountNumberPrefixType) Code() string {
	return t.code
}

func (t AccountNumberPrefixType) String() string {
	return t.name()
}

func (t AccountNumberPrefixType) name() string {
	switch t {
	case AccountNumberPrefixTypeOfficeName:
		return "OFFICE_NAME"
	case AccountNumberPrefixTypeClientType:
		return "CLIENT_TYPE"
	case AccountNumberPrefixTypeLoanProductShortName:
		return "LOAN_PRODUCT_SHORT_NAME"
	case AccountNumberPrefixTypeSavingsProductShortName:
		return "SAVINGS_PRODUCT_SHORT_NAME"
	case AccountNumberPrefixTypePrefixShortName:
		return "PREFIX_SHORT_NAME"
	default:
		return ""
	}
}

func AccountNumberPrefixTypeFromInt(i int) *AccountNumberPrefixType {
	for _, t := range allAccountNumberPrefixTypes {
		if t.value == i {
			v := t
			return &v
		}
	}
	return nil
}

func AccountNumberPrefixTypeMinValue() int {
	min := allAccountNumberPrefixTypes[0].value
	for _, t := range allAccountNumberPrefixTypes {
		if t.value < min {
			min = t.value
		}
	}
	return min
}

func AccountNumberPrefixTypeMaxValue() int {
	max := allAccountNumberPrefixTypes[0].value
	for _, t := range allAccountNumberPrefixTypes {
		if t.value > max {
			max = t.value
		}
	}
	return max
}

var (
	AccountNumberPrefixesForClientAccounts = []AccountNumberPrefixType{
		AccountNumberPrefixTypeOfficeName,
		AccountNumberPrefixTypeClientType,
		AccountNumberPrefixTypePrefixShortName,
	}

	AccountNumberPrefixesForLoanAccounts = []AccountNumberPrefixType{
		AccountNumberPrefixTypeOfficeName,
		AccountNumberPrefixTypeLoanProductShortName,
		AccountNumberPrefixTypePrefixShortName,
	}

	AccountNumberPrefixesForSavingsAccounts = []AccountNumberPrefixType{
		AccountNumberPrefixTypeOfficeName,
		AccountNumberPrefixTypeSavingsProductShortName,
		AccountNumberPrefixTypePrefixShortName,
	}

	AccountNumberPrefixesForCenters = []AccountNumberPrefixType{
		AccountNumberPrefixTypeOfficeName,
	}

	AccountNumberPrefixesForGroups = []AccountNumberPrefixType{
		AccountNumberPrefixTypeOfficeName,
	}

	AccountNumberPrefixesForWorkingCapitalLoanAccounts = []AccountNumberPrefixType{
		AccountNumberPrefixTypeOfficeName,
		AccountNumberPrefixTypeLoanProductShortName,
		AccountNumberPrefixTypePrefixShortName,
	}
)

// EntityAccountTypeAsEnumOptionData returns an EnumOptionData for the account
// type id, or nil if it does not resolve.
func EntityAccountTypeAsEnumOptionData(accountTypeID int) *data.EnumOptionData {
	return entityAccountTypeByEntityAccountType(EntityAccountTypeFromInt(accountTypeID))
}

func EntityAccountTypeAsEnumOptionDataList(entityAccountTypes []EntityAccountType) []*data.EnumOptionData {
	var optionDatas []*data.EnumOptionData
	for _, accountType := range entityAccountTypes {
		optionDatas = append(optionDatas, entityAccountTypeByEntityAccountType(accountType))
	}
	return optionDatas
}

func entityAccountTypeByEntityAccountType(accountType EntityAccountType) *data.EnumOptionData {
	return data.NewEnumOptionData(int64(accountType.Value()), accountType.Code(), accountType.String())
}

// AccountNumberPrefixTypeAsEnumOptionData returns an EnumOptionData for the
// prefix type id, or nil if it does not resolve.
func AccountNumberPrefixTypeAsEnumOptionData(accountNumberPrefixTypeID int) *data.EnumOptionData {
	prefixType := AccountNumberPrefixTypeFromInt(accountNumberPrefixTypeID)
	if prefixType == nil {
		return nil
	}
	return entityAccountTypeByPrefixType(*prefixType)
}

func AccountNumberPrefixTypeAsEnumOptionDataList(accountNumberPrefixTypes []AccountNumberPrefixType) []*data.EnumOptionData {
	var optionDatas []*data.EnumOptionData
	for _, accountNumberPrefixType := range accountNumberPrefixTypes {
		optionDatas = append(optionDatas, entityAccountTypeByPrefixType(accountNumberPrefixType))
	}
	return optionDatas
}

func entityAccountTypeByPrefixType(accountNumberPrefixType AccountNumberPrefixType) *data.EnumOptionData {
	return data.NewEnumOptionData(int64(accountNumberPrefixType.Value()), accountNumberPrefixType.Code(), accountNumberPrefixType.String())
}
