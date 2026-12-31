package notifsvc

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebhookPublisherSignatureAndDelivery(t *testing.T) {
	secret := []byte("webhook-secret-key-for-testing")
	var gotSig, gotType, gotIdem string
	var gotBody []byte

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSig = r.Header.Get("X-Fineract-Signature")
		gotType = r.Header.Get("X-Fineract-Event-Type")
		gotIdem = r.Header.Get("Idempotency-Key")
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	pub := NewWebhookPublisher(srv.URL, secret, srv.Client())
	payload := []byte(`{"loanId":101}`)
	if err := pub.Publish(context.Background(), "LoanApprovedBusinessEvent", "org.apache.fineract.avro.loan.v1.LoanAccountDataV1", payload, "evt-101"); err != nil {
		t.Fatalf("publish failed: %v", err)
	}
	wantSig := ComputeWebhookSignature(secret, payload)
	if gotSig != wantSig {
		t.Fatalf("signature mismatch: want %s got %s", wantSig, gotSig)
	}
	if gotType != "LoanApprovedBusinessEvent" || gotIdem != "evt-101" || string(gotBody) != string(payload) {
		t.Fatalf("unexpected webhook headers/body: type=%s idem=%s body=%s", gotType, gotIdem, string(gotBody))
	}
}
