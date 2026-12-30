package transfersvc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

func TestHTTPSagaExecutorAndCompensation(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	failDeposit := false

	savingsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls = append(calls, r.URL.Path+"?"+r.URL.RawQuery+"|"+r.Header.Get("Idempotency-Key"))
		mu.Unlock()
		if failDeposit && r.URL.Query().Get("command") == "deposit" {
			// Only fail the credit account (id=2), succeed compensation on id=1
			if r.URL.Path == "/v1/savingsaccounts/2/transactions" {
				w.WriteHeader(http.StatusConflict)
				return
			}
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer savingsSrv.Close()

	exec := NewHTTPSagaExecutor(savingsSrv.URL, "", savingsSrv.Client())
	fromID, toID := int64(1), int64(2)
	req := TransferSagaRequest{
		TransferID:           99,
		IdempotencyKey:       "idem-99",
		CurrencyCode:         "USD",
		Amount:               core.MustParseDecimal("50.00"),
		FromSavingsAccountID: &fromID,
		ToSavingsAccountID:   &toID,
	}

	// Happy path: debit then credit
	if err := exec.ExecuteDebitLeg(context.Background(), req); err != nil {
		t.Fatalf("debit failed: %v", err)
	}
	if err := exec.ExecuteCreditLeg(context.Background(), req); err != nil {
		t.Fatalf("credit failed: %v", err)
	}

	// Failure path: credit fails, compensate refunds source account
	failDeposit = true
	if err := exec.ExecuteCreditLeg(context.Background(), req); err == nil {
		t.Fatal("expected credit failure on account 2")
	}
	if err := exec.CompensateDebitLeg(context.Background(), req); err != nil {
		t.Fatalf("compensation failed: %v", err)
	}

	if len(calls) != 4 {
		t.Fatalf("expected 4 HTTP leg calls, got %d: %v", len(calls), calls)
	}
}
