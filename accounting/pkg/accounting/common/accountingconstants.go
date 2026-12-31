package common

import (
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// GLAccountType mirrors org.apache.fineract.accounting.glaccount.domain.GLAccountType.
type GLAccountType int

const (
	GLAccountTypeAsset     GLAccountType = 1
	GLAccountTypeLiability GLAccountType = 2
	GLAccountTypeEquity    GLAccountType = 3
	GLAccountTypeIncome    GLAccountType = 4
	GLAccountTypeExpense   GLAccountType = 5
)

var glAccountTypes = []GLAccountType{
	GLAccountTypeAsset, GLAccountTypeLiability, GLAccountTypeEquity,
	GLAccountTypeIncome, GLAccountTypeExpense,
}

func GLAccountTypeFromInt(v int) (GLAccountType, bool) {
	for _, t := range glAccountTypes {
		if int(t) == v {
			return t, true
		}
	}
	return 0, false
}

func (t GLAccountType) Code() string {
	switch t {
	case GLAccountTypeAsset:
		return "accountType.asset"
	case GLAccountTypeLiability:
		return "accountType.liability"
	case GLAccountTypeEquity:
		return "accountType.equity"
	case GLAccountTypeIncome:
		return "accountType.income"
	case GLAccountTypeExpense:
		return "accountType.expense"
	default:
		return ""
	}
}

func (t GLAccountType) String() string {
	switch t {
	case GLAccountTypeAsset:
		return "ASSET"
	case GLAccountTypeLiability:
		return "LIABILITY"
	case GLAccountTypeEquity:
		return "EQUITY"
	case GLAccountTypeIncome:
		return "INCOME"
	case GLAccountTypeExpense:
		return "EXPENSE"
	default:
		return ""
	}
}

func (t GLAccountType) IsAsset() bool     { return t == GLAccountTypeAsset }
func (t GLAccountType) IsLiability() bool { return t == GLAccountTypeLiability }
func (t GLAccountType) IsEquity() bool    { return t == GLAccountTypeEquity }
func (t GLAccountType) IsIncome() bool    { return t == GLAccountTypeIncome }
func (t GLAccountType) IsExpense() bool   { return t == GLAccountTypeExpense }

func GLAccountTypeOptions() []core.EnumOptionData {
	out := make([]core.EnumOptionData, 0, len(glAccountTypes))
	for _, t := range glAccountTypes {
		out = append(out, GLAccountTypeOption(t))
	}
	return out
}

func GLAccountTypeOption(t GLAccountType) core.EnumOptionData {
	return core.EnumOptionData{ID: int64(t), Code: t.Code(), Value: t.String()}
}

// GLAccountUsage mirrors GLAccountUsage.
type GLAccountUsage int

const (
	GLAccountUsageDetail GLAccountUsage = 1
	GLAccountUsageHeader GLAccountUsage = 2
)

var glAccountUsages = []GLAccountUsage{GLAccountUsageDetail, GLAccountUsageHeader}

func GLAccountUsageFromInt(v int) (GLAccountUsage, bool) {
	for _, u := range glAccountUsages {
		if int(u) == v {
			return u, true
		}
	}
	return 0, false
}

func (u GLAccountUsage) Code() string {
	switch u {
	case GLAccountUsageDetail:
		return "accountUsage.detail"
	case GLAccountUsageHeader:
		return "accountUsage.header"
	default:
		return ""
	}
}

func (u GLAccountUsage) String() string {
	switch u {
	case GLAccountUsageDetail:
		return "DETAIL"
	case GLAccountUsageHeader:
		return "HEADER"
	default:
		return ""
	}
}

func GLAccountUsageOptions() []core.EnumOptionData {
	out := make([]core.EnumOptionData, 0, len(glAccountUsages))
	for _, u := range glAccountUsages {
		out = append(out, GLAccountUsageOption(u))
	}
	return out
}

func GLAccountUsageOption(u GLAccountUsage) core.EnumOptionData {
	return core.EnumOptionData{ID: int64(u), Code: u.Code(), Value: u.String()}
}

// JournalEntryType mirrors JournalEntryType.
type JournalEntryType int

const (
	JournalEntryTypeCredit JournalEntryType = 1
	JournalEntryTypeDebit  JournalEntryType = 2
)

func JournalEntryTypeFromInt(v int) (JournalEntryType, bool) {
	switch v {
	case int(JournalEntryTypeCredit):
		return JournalEntryTypeCredit, true
	case int(JournalEntryTypeDebit):
		return JournalEntryTypeDebit, true
	default:
		return 0, false
	}
}

func (t JournalEntryType) Code() string {
	if t == JournalEntryTypeCredit {
		return "journalEntryType.credit"
	}
	return "journalEntrytType.debit"
}

func (t JournalEntryType) String() string {
	if t == JournalEntryTypeCredit {
		return "CREDIT"
	}
	return "DEBIT"
}

func (t JournalEntryType) IsCredit() bool { return t == JournalEntryTypeCredit }
func (t JournalEntryType) IsDebit() bool  { return t == JournalEntryTypeDebit }

func JournalEntryTypeOption(t JournalEntryType) core.EnumOptionData {
	return core.EnumOptionData{ID: int64(t), Code: t.Code(), Value: t.String()}
}

// PortfolioProductType mirrors PortfolioProductType.
type PortfolioProductType int

const (
	PortfolioProductTypeLoan               PortfolioProductType = 1
	PortfolioProductTypeSaving             PortfolioProductType = 2
	PortfolioProductTypeProvisioning       PortfolioProductType = 3
	PortfolioProductTypeShares             PortfolioProductType = 4
	PortfolioProductTypeClient             PortfolioProductType = 5
	PortfolioProductTypeWorkingCapitalLoan PortfolioProductType = 6
)

func PortfolioProductTypeFromInt(v int) (PortfolioProductType, bool) {
	switch v {
	case 1, 2, 3, 4, 5, 6:
		return PortfolioProductType(v), true
	default:
		return 0, false
	}
}

func (p PortfolioProductType) Code() string {
	switch p {
	case PortfolioProductTypeLoan:
		return "productType.loan"
	case PortfolioProductTypeSaving:
		return "productType.saving"
	case PortfolioProductTypeProvisioning:
		return "productType.provisioning"
	case PortfolioProductTypeShares:
		return "productType.shares"
	case PortfolioProductTypeClient:
		return "productType.client"
	case PortfolioProductTypeWorkingCapitalLoan:
		return "productType.workingCapitalLoan"
	default:
		return ""
	}
}

func (p PortfolioProductType) String() string {
	switch p {
	case PortfolioProductTypeLoan:
		return "LOAN"
	case PortfolioProductTypeSaving:
		return "SAVING"
	case PortfolioProductTypeProvisioning:
		return "PROVISIONING"
	case PortfolioProductTypeShares:
		return "SHARES"
	case PortfolioProductTypeClient:
		return "CLIENT"
	case PortfolioProductTypeWorkingCapitalLoan:
		return "WORKING CAPITAL LOAN"
	default:
		return ""
	}
}

func PortfolioProductTypeOption(p PortfolioProductType) core.EnumOptionData {
	return core.EnumOptionData{ID: int64(p), Code: p.Code(), Value: p.String()}
}

// FinancialActivity mirrors AccountingConstants.FinancialActivity.
type FinancialActivity struct {
	ID                  int
	Code                string
	MappedGLAccountType GLAccountType
}

var financialActivities = []FinancialActivity{
	{100, "assetTransfer", GLAccountTypeAsset},
	{200, "liabilityTransfer", GLAccountTypeLiability},
	{101, "cashAtMainVault", GLAccountTypeAsset},
	{102, "cashAtTeller", GLAccountTypeAsset},
	{300, "openingBalancesTransferContra", GLAccountTypeEquity},
	{103, "fundSource", GLAccountTypeAsset},
	{201, "payableDividends", GLAccountTypeLiability},
}

func FinancialActivityFromInt(v int) (FinancialActivity, bool) {
	for _, f := range financialActivities {
		if f.ID == v {
			return f, true
		}
	}
	return FinancialActivity{}, false
}

func AllFinancialActivities() []FinancialActivity {
	out := make([]FinancialActivity, len(financialActivities))
	copy(out, financialActivities)
	return out
}

func (f FinancialActivity) Name() string {
	return strings.ReplaceAll(strings.ToUpper(f.Code), "_", " ")
}

// Accounting tag code names from AccountingConstants.
const (
	AssetAccountTagsCodeName     = "AssetAccountTags"
	LiabilityAccountTagsCodeName = "LiabilityAccountTags"
	EquityAccountTagsCodeName    = "EquityAccountTags"
	IncomeAccountTagsCodeName    = "IncomeAccountTags"
	ExpenseAccountTagsCodeName   = "ExpenseAccountTags"
)

func TagCodeNameForAccountType(t GLAccountType) string {
	switch t {
	case GLAccountTypeAsset:
		return AssetAccountTagsCodeName
	case GLAccountTypeLiability:
		return LiabilityAccountTagsCodeName
	case GLAccountTypeEquity:
		return EquityAccountTagsCodeName
	case GLAccountTypeIncome:
		return IncomeAccountTagsCodeName
	case GLAccountTypeExpense:
		return ExpenseAccountTagsCodeName
	default:
		return ""
	}
}

// NameDecoratedFromHierarchy mirrors GLAccountProjection's NAME_DECORATED expression.
func NameDecoratedFromHierarchy(hierarchy, name string) string {
	dots := strings.Count(hierarchy, ".")
	indent := (dots - 1) * 4
	if indent < 0 {
		indent = 0
	}
	if indent > 40 {
		indent = 40
	}
	return strings.Repeat(".", indent) + name
}
