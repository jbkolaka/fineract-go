package portfolio

import "strings"

// PortfolioProductType represents the type of a portfolio product.
type PortfolioProductType struct {
	value int
	code  string
}

var (
	PortfolioProductTypeLoan               = PortfolioProductType{value: 1, code: "productType.loan"}
	PortfolioProductTypeSaving             = PortfolioProductType{value: 2, code: "productType.saving"}
	PortfolioProductTypeProvisioning       = PortfolioProductType{value: 3, code: "productType.provisioning"}
	PortfolioProductTypeShares             = PortfolioProductType{value: 4, code: "productType.shares"}
	PortfolioProductTypeClient             = PortfolioProductType{value: 5, code: "productType.client"}
	PortfolioProductTypeWorkingCapitalLoan = PortfolioProductType{value: 6, code: "productType.workingCapitalLoan"}
)

// allPortfolioProductTypes preserves the enum's declaration order for FromInt.
var allPortfolioProductTypes = []PortfolioProductType{
	PortfolioProductTypeLoan,
	PortfolioProductTypeSaving,
	PortfolioProductTypeClient,
	PortfolioProductTypeProvisioning,
	PortfolioProductTypeShares,
	PortfolioProductTypeWorkingCapitalLoan,
}

func (t PortfolioProductType) Value() int {
	return t.value
}

func (t PortfolioProductType) Code() string {
	return t.code
}

// String returns the enum name with underscores replaced by spaces,
// matching the Java toString() override.
func (t PortfolioProductType) String() string {
	return strings.ReplaceAll(t.name(), "_", " ")
}

// name returns the enum constant name, e.g. "WORKING_CAPITAL_LOAN".
func (t PortfolioProductType) name() string {
	switch t {
	case PortfolioProductTypeLoan:
		return "LOAN"
	case PortfolioProductTypeSaving:
		return "SAVING"
	case PortfolioProductTypeClient:
		return "CLIENT"
	case PortfolioProductTypeProvisioning:
		return "PROVISIONING"
	case PortfolioProductTypeShares:
		return "SHARES"
	case PortfolioProductTypeWorkingCapitalLoan:
		return "WORKING_CAPITAL_LOAN"
	default:
		return ""
	}
}

// PortfolioProductTypeFromInt returns the matching PortfolioProductType for
// the given int value, or nil if none matches (or if v is nil).
func PortfolioProductTypeFromInt(v *int) *PortfolioProductType {
	if v == nil {
		return nil
	}
	for _, t := range allPortfolioProductTypes {
		if t.value == *v {
			return &t
		}
	}
	return nil
}

func (t PortfolioProductType) IsSavingProduct() bool {
	return t == PortfolioProductTypeSaving
}

func (t PortfolioProductType) IsLoanProduct() bool {
	return t == PortfolioProductTypeLoan
}

func (t PortfolioProductType) IsClient() bool {
	return t == PortfolioProductTypeClient
}

func (t PortfolioProductType) IsShareProduct() bool {
	return t == PortfolioProductTypeShares
}

func (t PortfolioProductType) IsWorkingCapitalLoanProduct() bool {
	return t == PortfolioProductTypeWorkingCapitalLoan
}
