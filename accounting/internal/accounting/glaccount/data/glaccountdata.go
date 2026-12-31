package data

import (
	"github.com/jbkolaka/fineract-go/accounting/pkg/accounting/common"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// GLAccountData mirrors org.apache.fineract.accounting.glaccount.data.GLAccountData.
type GLAccountData struct {
	ID                         *int64                `json:"id,omitempty"`
	Name                       string                `json:"name,omitempty"`
	ParentID                   *int64                `json:"parentId,omitempty"`
	GlCode                     string                `json:"glCode,omitempty"`
	Disabled                   *bool                 `json:"disabled,omitempty"`
	ManualEntriesAllowed       *bool                 `json:"manualEntriesAllowed,omitempty"`
	Type                       *core.EnumOptionData  `json:"type,omitempty"`
	Usage                      *core.EnumOptionData  `json:"usage,omitempty"`
	Description                string                `json:"description,omitempty"`
	NameDecorated              string                `json:"nameDecorated,omitempty"`
	TagID                      *common.CodeValueData `json:"tagId,omitempty"`
	OrganizationRunningBalance *int64                `json:"organizationRunningBalance,omitempty"`
	Hierarchy                  string                `json:"-"`

	// template
	AccountTypeOptions            []core.EnumOptionData  `json:"accountTypeOptions,omitempty"`
	UsageOptions                  []core.EnumOptionData  `json:"usageOptions,omitempty"`
	AssetHeaderAccountOptions     []GLAccountData        `json:"assetHeaderAccountOptions,omitempty"`
	LiabilityHeaderAccountOptions []GLAccountData        `json:"liabilityHeaderAccountOptions,omitempty"`
	EquityHeaderAccountOptions    []GLAccountData        `json:"equityHeaderAccountOptions,omitempty"`
	IncomeHeaderAccountOptions    []GLAccountData        `json:"incomeHeaderAccountOptions,omitempty"`
	ExpenseHeaderAccountOptions   []GLAccountData        `json:"expenseHeaderAccountOptions,omitempty"`
	AllowedAssetsTagOptions       []common.CodeValueData `json:"allowedAssetsTagOptions,omitempty"`
	AllowedLiabilitiesTagOptions  []common.CodeValueData `json:"allowedLiabilitiesTagOptions,omitempty"`
	AllowedEquityTagOptions       []common.CodeValueData `json:"allowedEquityTagOptions,omitempty"`
	AllowedIncomeTagOptions       []common.CodeValueData `json:"allowedIncomeTagOptions,omitempty"`
	AllowedExpensesTagOptions     []common.CodeValueData `json:"allowedExpensesTagOptions,omitempty"`
}

// GLAccountDataForLookup mirrors GLAccountDataForLookup.
type GLAccountDataForLookup struct {
	ID     *int64 `json:"id,omitempty"`
	Name   string `json:"name,omitempty"`
	GlCode string `json:"glCode,omitempty"`
}

func CreateFrom(id int64) GLAccountData {
	return GLAccountData{ID: &id}
}

func SensibleDefaultsForNewGLAccountCreation(glAccType *int) GLAccountData {
	disabled := false
	manual := true
	accountType := common.GLAccountTypeAsset
	if glAccType != nil {
		if t, ok := common.GLAccountTypeFromInt(*glAccType); ok {
			accountType = t
		}
	}
	typ := common.GLAccountTypeOption(accountType)
	usage := common.GLAccountUsageOption(common.GLAccountUsageDetail)
	return GLAccountData{
		Disabled:             &disabled,
		ManualEntriesAllowed: &manual,
		Type:                 &typ,
		Usage:                &usage,
	}
}
