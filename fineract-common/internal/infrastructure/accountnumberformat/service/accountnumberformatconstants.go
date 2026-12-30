package service

const (
	// resource name for validation
	EntityName = "accountNumberFormat"

	// general
	LocaleParamName     = "locale"
	DateFormatParamName = "dateFormat"

	// REST end point
	ResourceRelativeURL = "/v1/accountnumberformats"

	// request parameters
	IDParamName              = "id"
	AccountTypeParamName     = "accountType"
	PrefixTypeParamName      = "prefixType"
	PrefixCharacterParamName = "prefixCharacter"

	// template related part of response
	AccountTypeOptionsParamName = "accountTypeOptions"
	PrefixTypeOptionsParamName  = "prefixTypeOptions"

	// Error message codes
	ExceptionDuplicateAccountType        = "error.msg.account.number.format.duplicate.account.type"
	ExceptionAccountNumberFormatNotFound = "error.msg.account.number.format.id.invalid"

	// JPA related constants
	AccountNumberFormatTableName    = "c_account_number_format"
	AccountTypeEnumColumnName       = "account_type_enum"
	PrefixTypeEnumColumnName        = "prefix_type_enum"
	AccountTypeUniqueConstraintName = "account_type_enum"
	PrefixCharacterColumnName       = "prefix_character"
)
