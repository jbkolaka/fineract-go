package service

import (
	"fmt"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// TaxComponentRate represents a single tax rate inside a Fineract tax group.
type TaxComponentRate struct {
	Name       string
	Percentage core.Decimal
}

// TaxSplit represents the computed tax breakdown for an amount.
type TaxSplit struct {
	BaseAmount core.Decimal
	TotalTax   core.Decimal
	Components map[string]core.Decimal
}

// SplitTax calculates exclusive or inclusive tax components using exact decimal math.
func SplitTax(amount core.Decimal, components []TaxComponentRate, inclusive bool, scale int) (TaxSplit, error) {
	if amount.IsNegative() {
		return TaxSplit{}, fmt.Errorf("amount cannot be negative")
	}
	hundred := core.DecimalFromInt64(100)
	totalPct := core.ZeroDecimal()
	for _, c := range components {
		if c.Percentage.IsNegative() {
			return TaxSplit{}, fmt.Errorf("tax percentage cannot be negative: %s", c.Name)
		}
		totalPct = totalPct.Add(c.Percentage)
	}
	base := amount
	if inclusive && totalPct.IsPositive() {
		divisor, err := core.DecimalFromInt64(1).Add(func() core.Decimal {
			r, _ := totalPct.Div(hundred)
			return r
		}()), error(nil)
		if err != nil {
			return TaxSplit{}, err
		}
		base, err = amount.Div(divisor)
		if err != nil {
			return TaxSplit{}, err
		}
		base = base.Round(scale, core.RoundingHalfEven)
	}
	compMap := make(map[string]core.Decimal, len(components))
	totalTax := core.ZeroDecimal()
	for _, c := range components {
		rate, _ := c.Percentage.Div(hundred)
		tax := base.Mul(rate).Round(scale, core.RoundingHalfEven)
		compMap[c.Name] = tax
		totalTax = totalTax.Add(tax)
	}
	return TaxSplit{
		BaseAmount: base,
		TotalTax:   totalTax,
		Components: compMap,
	}, nil
}
