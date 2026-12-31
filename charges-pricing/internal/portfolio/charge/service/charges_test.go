package service_test

import (
	"testing"

	chargesvc "github.com/jbkolaka/fineract-go/charges-pricing/internal/portfolio/charge/service"
	taxsvc "github.com/jbkolaka/fineract-go/charges-pricing/internal/portfolio/tax/service"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

func TestCalculateChargeAmount(t *testing.T) {
	principal := core.MustParseDecimal("1000.00")
	interest := core.MustParseDecimal("120.00")

	flat, err := chargesvc.CalculateChargeAmount(chargesvc.CalcFlat, core.MustParseDecimal("25.50"), principal, interest, nil, nil, 2)
	if err != nil || flat.StringFixed(2) != "25.50" {
		t.Fatalf("flat mismatch: %v %v", flat.StringFixed(2), err)
	}

	pct, err := chargesvc.CalculateChargeAmount(chargesvc.CalcPercentOfAmount, core.MustParseDecimal("2.5"), principal, interest, nil, nil, 2)
	if err != nil || pct.StringFixed(2) != "25.00" {
		t.Fatalf("pct mismatch: %v %v", pct.StringFixed(2), err)
	}

	minCap := core.MustParseDecimal("30.00")
	clampedMin, err := chargesvc.CalculateChargeAmount(chargesvc.CalcPercentOfAmount, core.MustParseDecimal("2.5"), principal, interest, &minCap, nil, 2)
	if err != nil || clampedMin.StringFixed(2) != "30.00" {
		t.Fatalf("minCap mismatch: %v %v", clampedMin.StringFixed(2), err)
	}

	maxCap := core.MustParseDecimal("20.00")
	clampedMax, err := chargesvc.CalculateChargeAmount(chargesvc.CalcPercentOfAmountAndInt, core.MustParseDecimal("10"), principal, interest, nil, &maxCap, 2)
	if err != nil || clampedMax.StringFixed(2) != "20.00" {
		t.Fatalf("maxCap mismatch: %v %v", clampedMax.StringFixed(2), err)
	}
}

func TestCalculateTaxSplit(t *testing.T) {
	base := core.MustParseDecimal("100.00")
	parts, total, err := taxsvc.CalculateTaxSplit(base, []core.Decimal{
		core.MustParseDecimal("10"),
		core.MustParseDecimal("6.5"),
	}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 2 || parts[0].StringFixed(2) != "10.00" || parts[1].StringFixed(2) != "6.50" || total.StringFixed(2) != "16.50" {
		t.Fatalf("unexpected tax split: parts=%v total=%s", parts, total.StringFixed(2))
	}
}
