package account

// PortfolioAccountType mirrors org.apache.fineract.portfolio.account.PortfolioAccountType.
type PortfolioAccountType int

const (
	PortfolioAccountTypeInvalid PortfolioAccountType = 0
	PortfolioAccountTypeLoan    PortfolioAccountType = 1
	PortfolioAccountTypeSavings PortfolioAccountType = 2
)

func (p PortfolioAccountType) Value() int { return int(p) }

func (p PortfolioAccountType) Code() string {
	switch p {
	case PortfolioAccountTypeLoan:
		return "accountType.loan"
	case PortfolioAccountTypeSavings:
		return "accountType.savings"
	default:
		return "accountType.invalid"
	}
}

func PortfolioAccountTypeFromInt(v int) PortfolioAccountType {
	switch v {
	case 1:
		return PortfolioAccountTypeLoan
	case 2:
		return PortfolioAccountTypeSavings
	default:
		return PortfolioAccountTypeInvalid
	}
}

func (p PortfolioAccountType) IsValid() bool {
	return p == PortfolioAccountTypeLoan || p == PortfolioAccountTypeSavings
}
