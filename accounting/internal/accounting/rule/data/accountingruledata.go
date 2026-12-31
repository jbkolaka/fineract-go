package data

import (
	"github.com/jbkolaka/fineract-go/accounting/pkg/accounting/common"
	glaccountdata "github.com/jbkolaka/fineract-go/accounting/internal/accounting/glaccount/data"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// AccountingRuleData mirrors org.apache.fineract.accounting.rule.data.AccountingRuleData.
type AccountingRuleData struct {
	ID                         *int64                                 `json:"id,omitempty"`
	OfficeID                   *int64                                 `json:"officeId,omitempty"`
	OfficeName                 string                                 `json:"officeName,omitempty"`
	Name                       string                                 `json:"name,omitempty"`
	Description                string                                 `json:"description,omitempty"`
	SystemDefined              bool                                   `json:"systemDefined"`
	AllowMultipleDebitEntries  bool                                   `json:"allowMultipleDebitEntries"`
	AllowMultipleCreditEntries bool                                   `json:"allowMultipleCreditEntries"`
	CreditTags                 []AccountingTagRuleData                `json:"creditTags,omitempty"`
	DebitTags                  []AccountingTagRuleData                `json:"debitTags,omitempty"`
	AllowedOffices             []common.OfficeData                    `json:"allowedOffices,omitempty"`
	AllowedAccounts            []glaccountdata.GLAccountData          `json:"allowedAccounts,omitempty"`
	AllowedCreditTagOptions    []common.CodeValueData                 `json:"allowedCreditTagOptions,omitempty"`
	AllowedDebitTagOptions     []common.CodeValueData                 `json:"allowedDebitTagOptions,omitempty"`
	CreditAccounts             []glaccountdata.GLAccountDataForLookup `json:"creditAccounts,omitempty"`
	DebitAccounts              []glaccountdata.GLAccountDataForLookup `json:"debitAccounts,omitempty"`
}

// AccountingTagRuleData mirrors AccountingTagRuleData.
type AccountingTagRuleData struct {
	ID              *int64                `json:"id,omitempty"`
	Tag             *common.CodeValueData `json:"tag,omitempty"`
	TransactionType *core.EnumOptionData  `json:"transactionType,omitempty"`
}
