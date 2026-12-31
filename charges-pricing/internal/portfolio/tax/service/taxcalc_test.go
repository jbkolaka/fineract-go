package service

import (
	"testing"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

func TestSplitTaxExclusiveAndInclusive(t *testing.T) {
	comps := []TaxComponentRate{
		{Name: "VAT", Percentage: core.MustParseDecimal("10")},
		{Name: "LEVY", Percentage: core.MustParseDecimal("5")},
	}
	excl, err := SplitTax(core.MustParseDecimal("100.00"), comps, false, 2)
	if err != nil {
		t.Fatal(err)
	}
	if excl.BaseAmount.StringFixed(2) != "100.00" || excl.TotalTax.StringFixed(2) != "15.00" {
		t.Fatalf("unexpected exclusive split: base=%s tax=%s", excl.BaseAmount.StringFixed(2), excl.TotalTax.StringFixed(2))
	}
	if excl.Components["VAT"].StringFixed(2) != "10.00" || excl.Components["LEVY"].StringFixed(2) != "5.00" {
		t.Fatalf("unexpected exclusive components: %+v", excl.Components)
	}

	incl, err := SplitTax(core.MustParseDecimal("115.00"), comps, true, 2)
	if err != nil {
		t.Fatal(err)
	}
	if incl.BaseAmount.StringFixed(2) != "100.00" || incl.TotalTax.StringFixed(2) != "15.00" {
		t.Fatalf("unexpected inclusive split: base=%s tax=%s", incl.BaseAmount.StringFixed(2), incl.TotalTax.StringFixed(2))
	}
}
