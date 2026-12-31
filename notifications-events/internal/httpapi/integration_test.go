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

	"github.com/jbkolaka/fineract-go/fineract-common/contentstore"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/config"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/httpapi"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/store/postgres"
)

func TestIntegrationNotificationsEventsAndInterop(t *testing.T) {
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
	cs, err := contentstore.NewLocalFileStore(t.TempDir())
	if err != nil {
		t.Fatalf("content store: %v", err)
	}
	secret := "0123456789abcdef0123456789abcdef"
	srv := httptest.NewServer(httpapi.New(config.Config{TokenSecret: secret, EventBroker: "noop"}, store, cs).Handler())
	defer srv.Close()

	tok, _ := security.SignAccessToken(security.AccessTokenData{
		UserID: 7, Username: "alice", OfficeID: 1, Authenticated: true,
		Permissions: []string{"ALL_FUNCTIONS"},
		ExpiresAt:   time.Now().Add(time.Hour).Unix(),
	}, []byte(secret))

	resp, err := http.Get(srv.URL + "/readyz")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("readyz failed: %v %v", err, resp)
	}

	// Create notification -> list unread -> mark all read
	nReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/notifications",
		bytes.NewBufferString(`{"objectType":"loan","objectId":1,"action":"approved","content":"Loan approved","recipientIds":[7]}`))
	nReq.Header.Set("Authorization", "Bearer "+tok)
	nResp, err := http.DefaultClient.Do(nReq)
	if err != nil || nResp.StatusCode != http.StatusOK {
		t.Fatalf("create notification failed: err=%v status=%v", err, nResp.StatusCode)
	}
	_ = nResp.Body.Close()

	lReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/v1/notifications?isRead=false", nil)
	lReq.Header.Set("Authorization", "Bearer "+tok)
	lResp, err := http.DefaultClient.Do(lReq)
	if err != nil || lResp.StatusCode != http.StatusOK {
		t.Fatalf("list notifications failed: err=%v status=%v", err, lResp.StatusCode)
	}
	var items []map[string]any
	_ = json.NewDecoder(lResp.Body).Decode(&items)
	_ = lResp.Body.Close()
	if len(items) == 0 {
		t.Fatal("expected at least 1 unread notification")
	}

	// Register & lookup interoperation party
	msisdn := fmt.Sprintf("2547%08d", time.Now().UnixNano()%100000000)
	iReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/interoperation/parties/MSISDN/"+msisdn,
		bytes.NewBufferString(`{"accountId":101}`))
	iReq.Header.Set("Authorization", "Bearer "+tok)
	iResp, err := http.DefaultClient.Do(iReq)
	if err != nil || iResp.StatusCode != http.StatusOK {
		t.Fatalf("register interop failed: err=%v status=%v", err, iResp.StatusCode)
	}
	_ = iResp.Body.Close()

	gReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/v1/interoperation/parties/MSISDN/"+msisdn, nil)
	gReq.Header.Set("Authorization", "Bearer "+tok)
	gResp, err := http.DefaultClient.Do(gReq)
	if err != nil || gResp.StatusCode != http.StatusOK {
		t.Fatalf("get interop failed: err=%v status=%v", err, gResp.StatusCode)
	}
	_ = gResp.Body.Close()
}
