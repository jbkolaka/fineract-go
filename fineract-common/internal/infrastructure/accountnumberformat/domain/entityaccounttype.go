package domain

// EntityAccountType represents the account type for an account number format.
type EntityAccountType struct {
	value int
	code  string
}

var (
	EntityAccountTypeClient             = EntityAccountType{value: 1, code: "accountType.client"}
	EntityAccountTypeLoan               = EntityAccountType{value: 2, code: "accountType.loan"}
	EntityAccountTypeSavings            = EntityAccountType{value: 3, code: "accountType.savings"}
	EntityAccountTypeCenter             = EntityAccountType{value: 4, code: "accountType.center"}
	EntityAccountTypeGroup              = EntityAccountType{value: 5, code: "accountType.group"}
	EntityAccountTypeShares             = EntityAccountType{value: 6, code: "accountType.shares"}
	EntityAccountTypeWorkingCapitalLoan = EntityAccountType{value: 7, code: "accountType.workingCapitalLoan"}
)

var allEntityAccountTypes = []EntityAccountType{
	EntityAccountTypeClient,
	EntityAccountTypeLoan,
	EntityAccountTypeSavings,
	EntityAccountTypeCenter,
	EntityAccountTypeGroup,
	EntityAccountTypeShares,
	EntityAccountTypeWorkingCapitalLoan,
}

func (t EntityAccountType) Value() int {
	return t.value
}

func (t EntityAccountType) Code() string {
	return t.code
}

func (t EntityAccountType) String() string {
	return t.name()
}

func (t EntityAccountType) name() string {
	switch t {
	case EntityAccountTypeClient:
		return "CLIENT"
	case EntityAccountTypeLoan:
		return "LOAN"
	case EntityAccountTypeSavings:
		return "SAVINGS"
	case EntityAccountTypeCenter:
		return "CENTER"
	case EntityAccountTypeGroup:
		return "GROUP"
	case EntityAccountTypeShares:
		return "SHARES"
	case EntityAccountTypeWorkingCapitalLoan:
		return "WORKING_CAPITAL_LOAN"
	default:
		return ""
	}
}

func EntityAccountTypeFromInt(i int) EntityAccountType {
	for _, t := range allEntityAccountTypes {
		if t.value == i {
			return t
		}
	}
	return EntityAccountType{}
}

func EntityAccountTypeMinValue() int {
	min := allEntityAccountTypes[0].value
	for _, t := range allEntityAccountTypes {
		if t.value < min {
			min = t.value
		}
	}
	return min
}

func EntityAccountTypeMaxValue() int {
	max := allEntityAccountTypes[0].value
	for _, t := range allEntityAccountTypes {
		if t.value > max {
			max = t.value
		}
	}
	return max
}

func (t EntityAccountType) IsClientAccount() bool {
	return t.value == EntityAccountTypeClient.value
}

func (t EntityAccountType) IsLoanAccount() bool {
	return t.value == EntityAccountTypeLoan.value
}

func (t EntityAccountType) IsSavingsAccount() bool {
	return t.value == EntityAccountTypeSavings.value
}

func (t EntityAccountType) IsCenterAccount() bool {
	return t.value == EntityAccountTypeCenter.value
}

func (t EntityAccountType) IsGroupAccount() bool {
	return t.value == EntityAccountTypeGroup.value
}

// AllEntityAccountTypes returns all supported entity account types.
func AllEntityAccountTypes() []EntityAccountType {
	out := make([]EntityAccountType, len(allEntityAccountTypes))
	copy(out, allEntityAccountTypes)
	return out
}
