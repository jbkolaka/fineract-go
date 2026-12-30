package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/config"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/httpapi"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

func TestIntegrationTransfersAndInvestor(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	store, err := postgres.Open(ctx, dbURL)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	secret := "0123456789abcdef0123456789abcdef"
	srv := httptest.NewServer(httpapi.New(config.Config{TokenSecret: secret}, store).Handler())
	defer srv.Close()

	tok, _ := security.SignAccessToken(security.AccessTokenData{
		UserID: 1, Username: "admin", OfficeID: 1, Authenticated: true,
		Permissions: []string{"ALL_FUNCTIONS"},
		ExpiresAt:   time.Now().Add(time.Hour).Unix(),
	}, []byte(secret))

	// Readyz
	resp, err := http.Get(srv.URL + "/readyz")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("readyz failed: err=%v resp=%v", err, resp)
	}
	// Unauthorized without token
	resp, _ = http.Get(srv.URL + "/v1/accounttransfers")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}

	// Idempotent account transfer creation
	idemKey := fmt.Sprintf("it-transfer-%d", time.Now().UnixNano())
	body := `{"fromClientId":1,"toClientId":2,"fromAccountId":10,"toAccountId":20,"transferAmount":"100.00","currencyCode":"USD"}`
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/accounttransfers", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Idempotency-Key", idemKey)
	resp, err = http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("create transfer failed: err=%v status=%v", err, resp.StatusCode)
	}
	var res1 map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&res1)
	_ = resp.Body.Close()

	// Replay with same idempotency key returns same resourceId
	req2, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/accounttransfers", bytes.NewBufferString(body))
	req2.Header.Set("Authorization", "Bearer "+tok)
	req2.Header.Set("Idempotency-Key", idemKey)
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil || resp2.StatusCode != http.StatusOK {
		t.Fatalf("replay transfer failed: err=%v status=%v", err, resp2.StatusCode)
	}
	var res2 map[string]any
	_ = json.NewDecoder(resp2.Body).Decode(&res2)
	_ = resp2.Body.Close()
	if res1["resourceId"] != res2["resourceId"] {
		t.Fatalf("idempotency broken: first=%v replay=%v", res1["resourceId"], res2["resourceId"])
	}

	// Investor sale -> activate -> buyback lifecycle
	extID := fmt.Sprintf("ext-%d", time.Now().UnixNano())
	saleReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/external-asset-owners/transfers/loans/55",
		bytes.NewBufferString(fmt.Sprintf(`{"ownerExternalId":"owner-1","transferExternalId":"%s","purchasePriceRatio":"1.00"}`, extID)))
	saleReq.Header.Set("Authorization", "Bearer "+tok)
	saleResp, err := http.DefaultClient.Do(saleReq)
	if err != nil || saleResp.StatusCode != http.StatusOK {
		t.Fatalf("initiate sale failed: err=%v status=%v", err, saleResp.StatusCode)
	}
	var saleRes struct {
		ResourceID int64 `json:"resourceId"`
	}
	_ = json.NewDecoder(saleResp.Body).Decode(&saleRes)
	_ = saleResp.Body.Close()

	for _, cmd := range []string{"activate", "buyback"} {
		treq, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/v1/external-asset-owners/transfers/%d?command=%s", srv.URL, saleRes.ResourceID, cmd), nil)
		treq.Header.Set("Authorization", "Bearer "+tok)
		tresp, err := http.DefaultClient.Do(treq)
		if err != nil || tresp.StatusCode != http.StatusOK {
			t.Fatalf("investor %s failed: err=%v status=%v", cmd, err, tresp.StatusCode)
		}
		_ = tresp.Body.Close()
	}
}
