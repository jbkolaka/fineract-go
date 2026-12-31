package batchcobsvc

import (
	"testing"
)

func TestOrderBatchRequestsAndSubstitute(t *testing.T) {
	ref1 := int64(1)
	reqs := []BatchRequest{
		{RequestID: 2, RelativeURL: "clients/$.clientId/accounts", Method: "GET", Reference: &ref1},
		{RequestID: 1, RelativeURL: "clients", Method: "POST"},
	}
	ordered, err := OrderBatchRequests(reqs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ordered) != 2 || ordered[0].RequestID != 1 || ordered[1].RequestID != 2 {
		t.Fatalf("unexpected order: %+v", ordered)
	}
	got := SubstituteJSONPath("clients/$.clientId/loans/$.loanId", `{"clientId":42,"loanId":99}`)
	if got != "clients/42/loans/99" {
		t.Fatalf("expected clients/42/loans/99, got %s", got)
	}
}

func TestOrderBatchRequestsCycleAndMissingRef(t *testing.T) {
	ref2 := int64(2)
	ref1 := int64(1)
	_, err := OrderBatchRequests([]BatchRequest{
		{RequestID: 1, Reference: &ref2},
		{RequestID: 2, Reference: &ref1},
	})
	if err == nil {
		t.Fatal("expected cycle error, got nil")
	}

	missing := int64(999)
	_, err = OrderBatchRequests([]BatchRequest{
		{RequestID: 1, Reference: &missing},
	})
	if err == nil {
		t.Fatal("expected missing reference error, got nil")
	}
}

func TestBuildPartitions(t *testing.T) {
	parts := BuildPartitions([]int64{10, 20, 30, 40, 50}, 2)
	if len(parts) != 3 {
		t.Fatalf("expected 3 partitions, got %d", len(parts))
	}
	if parts[0].MinAccountID != 10 || parts[0].MaxAccountID != 20 {
		t.Fatalf("unexpected first partition: %+v", parts[0])
	}
	if parts[2].MinAccountID != 50 || parts[2].MaxAccountID != 50 {
		t.Fatalf("unexpected last partition: %+v", parts[2])
	}
}

func TestValidateMakerCheckerDecision(t *testing.T) {
	if err := ValidateMakerCheckerDecision(ProcessingResultAwaitingApproval, 1, 2); err != nil {
		t.Fatalf("expected valid decision, got %v", err)
	}
	if err := ValidateMakerCheckerDecision(ProcessingResultAwaitingApproval, 7, 7); err == nil {
		t.Fatal("expected self-approval rejection, got nil")
	}
	if err := ValidateMakerCheckerDecision(ProcessingResultProcessed, 1, 2); err == nil {
		t.Fatal("expected already-processed rejection, got nil")
	}
}
