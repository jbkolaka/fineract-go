package loanschedulecalc

import (
	"testing"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

func TestGenerateScheduleFlatAndDecliningBalance(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	principal := core.MustParseDecimal("1000.00")

	for _, method := range []InterestMethod{InterestMethodFlat, InterestMethodDecliningBalance} {
		sched, err := GenerateSchedule(ScheduleRequest{
			Principal:        principal,
			AnnualRatePct:    core.MustParseDecimal("12.00"),
			Installments:     12,
			DisbursementDate: start,
			UseMonthlyDates:  true,
			InterestMethod:   method,
			CurrencyScale:    2,
		})
		if err != nil {
			t.Fatalf("method %d failed: %v", method, err)
		}
		if len(sched) != 12 {
			t.Fatalf("expected 12 installments, got %d", len(sched))
		}
		sumPrin := core.ZeroDecimal()
		for _, inst := range sched {
			sumPrin = sumPrin.Add(inst.PrincipalDue)
		}
		if !sumPrin.Equal(principal) {
			t.Fatalf("method %d principal sum mismatch: want %s got %s", method, principal.StringFixed(2), sumPrin.StringFixed(2))
		}
		if !sched[len(sched)-1].PrincipalBalance.IsZero() {
			t.Fatalf("method %d final balance not zero: %s", method, sched[len(sched)-1].BalanceStr)
		}
	}
}

func TestAllocateRepaymentStandardOrder(t *testing.T) {
	alloc := AllocateRepayment(
		core.MustParseDecimal("150.00"),
		core.MustParseDecimal("10.00"),
		core.MustParseDecimal("20.00"),
		core.MustParseDecimal("50.00"),
		core.MustParseDecimal("100.00"),
	)
	if alloc.PenaltyPaid.StringFixed(2) != "10.00" ||
		alloc.FeePaid.StringFixed(2) != "20.00" ||
		alloc.InterestPaid.StringFixed(2) != "50.00" ||
		alloc.PrincipalPaid.StringFixed(2) != "70.00" ||
		alloc.Overpaid.StringFixed(2) != "0.00" {
		t.Fatalf("unexpected allocation: %+v", alloc)
	}
	over := AllocateRepayment(
		core.MustParseDecimal("200.00"),
		core.MustParseDecimal("10.00"),
		core.MustParseDecimal("20.00"),
		core.MustParseDecimal("50.00"),
		core.MustParseDecimal("100.00"),
	)
	if over.Overpaid.StringFixed(2) != "20.00" {
		t.Fatalf("expected 20.00 overpayment, got %s", over.Overpaid.StringFixed(2))
	}
}
