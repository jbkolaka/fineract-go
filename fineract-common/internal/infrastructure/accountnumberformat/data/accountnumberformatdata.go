package data

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// AccountNumberFormatData holds an account number format and its template options.
type AccountNumberFormatData struct {
	ID                 *int64                            `json:"id"`
	AccountType        *data.EnumOptionData              `json:"accountType"`
	PrefixType         *data.EnumOptionData              `json:"prefixType"`
	AccountTypeOptions []*data.EnumOptionData            `json:"accountTypeOptions"`
	PrefixTypeOptions  map[string][]*data.EnumOptionData `json:"prefixTypeOptions"`
	PrefixCharacter    *string                           `json:"prefixCharacter"`
}

// NewAccountNumberFormatData creates an AccountNumberFormatData with the given
// id, account type, prefix type and prefix character.
func NewAccountNumberFormatData(id *int64, accountType, prefixType *data.EnumOptionData, prefixCharacter *string) *AccountNumberFormatData {
	return &AccountNumberFormatData{
		ID:              id,
		AccountType:     accountType,
		PrefixType:      prefixType,
		PrefixCharacter: prefixCharacter,
	}
}

// NewAccountNumberFormatDataTemplate creates an AccountNumberFormatData with
// template options.
func NewAccountNumberFormatDataTemplate(accountTypeOptions []*data.EnumOptionData, prefixTypeOptions map[string][]*data.EnumOptionData) *AccountNumberFormatData {
	return &AccountNumberFormatData{
		AccountTypeOptions: accountTypeOptions,
		PrefixTypeOptions:  prefixTypeOptions,
	}
}

// TemplateOnTop sets the template options on this data object.
func (d *AccountNumberFormatData) TemplateOnTop(accountTypeOptions []*data.EnumOptionData, prefixTypeOptions map[string][]*data.EnumOptionData) {
	d.AccountTypeOptions = accountTypeOptions
	d.PrefixTypeOptions = prefixTypeOptions
}
