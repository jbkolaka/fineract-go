package common

import (
	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// GLAccountTypeOption mirrors AccountingEnumerations.gLAccountType.
func GLAccountTypeOption(id int) *core.EnumOptionData {
	v := int64(id)
	return &core.EnumOptionData{ID: &v}
}

// AccountingRuleTypeOption mirrors AccountingEnumerations.accountingRuleType.
func AccountingRuleTypeOption(t AccountingRuleType) *core.EnumOptionData {
	return t.ToEnumOptionData()
}
