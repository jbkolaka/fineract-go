package common

import (
	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// GLAccountTypeOptionByID mirrors AccountingEnumerations.gLAccountType.
func GLAccountTypeOptionByID(id int) *core.EnumOptionData {
	return &core.EnumOptionData{ID: int64(id)}
}

// AccountingRuleTypeOption mirrors AccountingEnumerations.accountingRuleType.
func AccountingRuleTypeOption(t AccountingRuleType) *core.EnumOptionData {
	return t.ToEnumOptionData()
}
