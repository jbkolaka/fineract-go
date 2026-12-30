package domain

// AccountNumberFormat is the persistent entity for an account number format.
type AccountNumberFormat struct {
	// ID and audit fields inherited from AbstractPersistableCustom<Long>
	ID              int64
	AccountTypeEnum int
	PrefixEnum      *int
	PrefixCharacter *string
}

func NewAccountNumberFormat(entityAccountType EntityAccountType, prefixType *AccountNumberPrefixType, prefixCharacter *string) *AccountNumberFormat {
	f := &AccountNumberFormat{
		AccountTypeEnum: entityAccountType.Value(),
		PrefixCharacter: prefixCharacter,
	}
	if prefixType != nil {
		v := prefixType.Value()
		f.PrefixEnum = &v
	}
	return f
}

func (f *AccountNumberFormat) AccountTypeEnumValue() int {
	return f.AccountTypeEnum
}

func (f *AccountNumberFormat) PrefixCharacterValue() *string {
	return f.PrefixCharacter
}

func (f *AccountNumberFormat) AccountType() EntityAccountType {
	return EntityAccountTypeFromInt(f.AccountTypeEnum)
}

func (f *AccountNumberFormat) SetAccountTypeEnum(accountTypeEnum int) {
	f.AccountTypeEnum = accountTypeEnum
}

func (f *AccountNumberFormat) SetAccountType(entityAccountType EntityAccountType) {
	f.SetAccountTypeEnum(entityAccountType.Value())
}

func (f *AccountNumberFormat) PrefixEnumValue() *int {
	return f.PrefixEnum
}

func (f *AccountNumberFormat) SetPrefixEnum(prefixEnum *int) {
	f.PrefixEnum = prefixEnum
}

func (f *AccountNumberFormat) SetPrefix(accountNumberPrefixType AccountNumberPrefixType) {
	v := accountNumberPrefixType.Value()
	f.SetPrefixEnum(&v)
}

func (f *AccountNumberFormat) SetPrefixCharacter(prefixCharacter *string) {
	f.PrefixCharacter = prefixCharacter
}
