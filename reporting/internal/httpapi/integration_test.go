package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/reporting/internal/config"
	"github.com/jbkolaka/fineract-go/reporting/internal/httpapi"
	"github.com/jbkolaka/fineract-go/reporting/internal/store/postgres"
)

func TestIntegrationReportsTemplatesAndSurveys(t *testing.T) {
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

	resp, err := http.Get(srv.URL + "/readyz")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("readyz failed: %v %v", err, resp)
	}

	// Unsafe report SQL must be rejected with 400
	badReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/reports",
		bytes.NewBufferString(`{"reportName":"bad","reportType":"Table","reportSql":"DROP TABLE stretchy_report"}`))
	badReq.Header.Set("Authorization", "Bearer "+tok)
	badResp, err := http.DefaultClient.Do(badReq)
	if err != nil || badResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for unsafe SQL, got err=%v status=%v", err, badResp.StatusCode)
	}
	_ = badResp.Body.Close()

	// Safe report succeeds
	rname := fmt.Sprintf("rep-%d", time.Now().UnixNano())
	okReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/reports",
		bytes.NewBufferString(fmt.Sprintf(`{"reportName":"%s","reportType":"Table","reportSql":"SELECT 1 AS ok"}`, rname)))
	okReq.Header.Set("Authorization", "Bearer "+tok)
	okResp, err := http.DefaultClient.Do(okReq)
	if err != nil || okResp.StatusCode != http.StatusOK {
		t.Fatalf("create safe report failed: err=%v status=%v", err, okResp.StatusCode)
	}
	_ = okResp.Body.Close()

	// Template create + render
	tname := fmt.Sprintf("tmpl-%d", time.Now().UnixNano())
	tReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/templates",
		bytes.NewBufferString(fmt.Sprintf(`{"name":"%s","text":"Hi {{.name}}","entity":0,"type":0}`, tname)))
	tReq.Header.Set("Authorization", "Bearer "+tok)
	tResp, err := http.DefaultClient.Do(tReq)
	if err != nil || tResp.StatusCode != http.StatusOK {
		t.Fatalf("create template failed: err=%v status=%v", err, tResp.StatusCode)
	}
	var tr struct{ ResourceID int64 `json:"resourceId"` }
	_ = json.NewDecoder(tResp.Body).Decode(&tr)
	_ = tResp.Body.Close()

	rReq, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/v1/templates/%d", srv.URL, tr.ResourceID),
		bytes.NewBufferString(`{"name":"Alice"}`))
	rReq.Header.Set("Authorization", "Bearer "+tok)
	rResp, err := http.DefaultClient.Do(rReq)
	if err != nil || rResp.StatusCode != http.StatusOK {
		t.Fatalf("render template failed: err=%v status=%v", err, rResp.StatusCode)
	}
	rendered, _ := io.ReadAll(rResp.Body)
	_ = rResp.Body.Close()
	if strings.TrimSpace(string(rendered)) != "Hi Alice" {
		t.Fatalf("unexpected rendered output: %q", string(rendered))
	}
}
