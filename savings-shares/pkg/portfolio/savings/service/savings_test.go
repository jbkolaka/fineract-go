package service_test

import (
	"testing"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	savingssvc "github.com/jbkolaka/fineract-go/savings-shares/pkg/portfolio/savings/service"
)

func TestDailyBalanceInterestAndOverdraft(t *testing.T) {
	// 10,000 * 3.65% / 365 * 30 days = 30.00
	interest, err := savingssvc.CalculateDailyBalanceInterest(
		core.MustParseDecimal("10000"),
		core.MustParseDecimal("3.65"),
		30, 365, 2,
	)
	if err != nil || interest.StringFixed(2) != "30.00" {
		t.Fatalf("want 30.00, got %s (err=%v)", interest.StringFixed(2), err)
	}

	// Withdrawal exceeding non-overdraft balance rejected
	if _, err := savingssvc.ApplySavingsBalanceChange(core.MustParseDecimal("100"), core.MustParseDecimal("100.01"), core.ZeroDecimal(), false, true); err == nil {
		t.Fatal("expected insufficient funds error")
	}

	// Withdrawal within overdraft limit allowed
	next, err := savingssvc.ApplySavingsBalanceChange(core.MustParseDecimal("100"), core.MustParseDecimal("150"), core.MustParseDecimal("100"), true, true)
	if err != nil || next.StringFixed(2) != "-50.00" {
		t.Fatalf("want -50.00, got %s (err=%v)", next.StringFixed(2), err)
	}
}
