package transfersvc

import (
	"testing"
	"time"
)

func TestValidateTransferAmount(t *testing.T) {
	amt, err := ValidateTransferAmount("125.50")
	if err != nil {
		t.Fatalf("expected valid amount, got error: %v", err)
	}
	if got := amt.StringFixed(2); got != "125.50" {
		t.Fatalf("expected 125.50, got %s", got)
	}
	for _, bad := range []string{"", "0", "-10.00", "abc"} {
		if _, err := ValidateTransferAmount(bad); err == nil {
			t.Fatalf("expected error for %q, got nil", bad)
		}
	}
}

func TestIsStandingInstructionDue(t *testing.T) {
	validFrom := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	validTill := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	if !IsStandingInstructionDue(StandingStatusActive, validFrom, &validTill, nil, RecurrenceFrequencyMonths, 1, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("expected first run on validFrom to be due")
	}
	if IsStandingInstructionDue(StandingStatusDisabled, validFrom, &validTill, nil, RecurrenceFrequencyMonths, 1, time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("expected disabled instruction not to be due")
	}
	lastRun := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	if IsStandingInstructionDue(StandingStatusActive, validFrom, &validTill, &lastRun, RecurrenceFrequencyMonths, 1, time.Date(2026, 2, 14, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("expected monthly instruction before interval to not be due")
	}
	if !IsStandingInstructionDue(StandingStatusActive, validFrom, &validTill, &lastRun, RecurrenceFrequencyMonths, 1, time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("expected monthly instruction on interval to be due")
	}
	if IsStandingInstructionDue(StandingStatusActive, validFrom, &validTill, &lastRun, RecurrenceFrequencyDays, 1, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("expected instruction after validTill to not be due")
	}
}

func TestValidateInvestorTransition(t *testing.T) {
	okCases := [][2]string{
		{InvestorStatusPending, InvestorStatusActive},
		{InvestorStatusPending, InvestorStatusCancelled},
		{InvestorStatusPending, InvestorStatusDeclined},
		{InvestorStatusActive, InvestorStatusBuyback},
	}
	for _, tc := range okCases {
		if err := ValidateInvestorTransition(tc[0], tc[1]); err != nil {
			t.Fatalf("expected %s->%s allowed, got %v", tc[0], tc[1], err)
		}
	}
	badCases := [][2]string{
		{InvestorStatusPending, InvestorStatusBuyback},
		{InvestorStatusCancelled, InvestorStatusActive},
		{InvestorStatusBuyback, InvestorStatusActive},
		{InvestorStatusActive, InvestorStatusCancelled},
	}
	for _, tc := range badCases {
		if err := ValidateInvestorTransition(tc[0], tc[1]); err == nil {
			t.Fatalf("expected %s->%s rejected, got nil", tc[0], tc[1])
		}
	}
}
