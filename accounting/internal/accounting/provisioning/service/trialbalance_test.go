package service_test

import (
	"testing"

	provsvc "github.com/jbkolaka/fineract-go/accounting/internal/accounting/provisioning/service"
)

func TestComputeTrialBalance(t *testing.T) {
	balanced, err := provsvc.ComputeTrialBalance([]provsvc.TrialBalanceLine{
		{GLCode: "1001", TotalDebits: "100.10", TotalCredits: "0.00"},
		{GLCode: "2001", TotalDebits: "0.00", TotalCredits: "0.20"},
		{GLCode: "3001", TotalDebits: "0.00", TotalCredits: "99.90"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !balanced.Balanced || balanced.TotalDebits != "100.100000" || balanced.TotalCredits != "100.100000" {
		t.Fatalf("expected balanced trial balance, got %+v", balanced)
	}

	unbalanced, err := provsvc.ComputeTrialBalance([]provsvc.TrialBalanceLine{
		{GLCode: "1001", TotalDebits: "100.01", TotalCredits: "0.00"},
		{GLCode: "2001", TotalDebits: "0.00", TotalCredits: "100.00"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if unbalanced.Balanced {
		t.Fatalf("expected unbalanced trial balance, got %+v", unbalanced)
	}
}
