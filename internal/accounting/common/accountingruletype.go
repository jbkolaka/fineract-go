package common

import (
	"fmt"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// AccountingRuleType mirrors org.apache.fineract.accounting.common.AccountingRuleType.
type AccountingRuleType int

const (
	AccountingRuleTypeNone           AccountingRuleType = 1
	AccountingRuleTypeCashBased      AccountingRuleType = 2
	AccountingRuleTypeAccrualPeriodic AccountingRuleType = 3
	AccountingRuleTypeAccrualUpfront AccountingRuleType = 4
)

func (t AccountingRuleType) Value() int { return int(t) }

func (t AccountingRuleType) Code() string {
	switch t {
	case AccountingRuleTypeNone:
		return "accountingRuleType.none"
	case AccountingRuleTypeCashBased:
		return "accountingRuleType.cash"
	case AccountingRuleTypeAccrualPeriodic:
		return "accountingRuleType.accrual.periodic"
	case AccountingRuleTypeAccrualUpfront:
		return "accountingRuleType.accrual.upfront"
	default:
		return ""
	}
}

func (t AccountingRuleType) Description() string {
	switch t {
	case AccountingRuleTypeNone:
		return "No accounting"
	case AccountingRuleTypeCashBased:
		return "Cash based accounting"
	case AccountingRuleTypeAccrualPeriodic:
		return "Periodic accrual accounting"
	case AccountingRuleTypeAccrualUpfront:
		return "Upfront accrual accounting"
	default:
		return ""
	}
}

func (t AccountingRuleType) String() string {
	return fmt.Sprintf("%v", t)
}

func AccountingRuleTypeFromInt(v int) AccountingRuleType {
	switch v {
	case 1:
		return AccountingRuleTypeNone
	case 2:
		return AccountingRuleTypeCashBased
	case 3:
		return AccountingRuleTypeAccrualPeriodic
	case 4:
		return AccountingRuleTypeAccrualUpfront
	default:
		return AccountingRuleTypeNone
	}
}

func (t AccountingRuleType) ToEnumOptionData() *core.EnumOptionData {
	v := int64(t.Value())
	return &core.EnumOptionData{ID: &v, Code: t.Code(), Value: t.Description()}
}