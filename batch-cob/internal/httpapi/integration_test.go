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

	"github.com/jbkolaka/fineract-go/batch-cob/internal/config"
	"github.com/jbkolaka/fineract-go/batch-cob/internal/httpapi"
	"github.com/jbkolaka/fineract-go/batch-cob/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

func TestIntegrationBatchCOBAndJobs(t *testing.T) {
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

	// Execute batch
	batchReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/batches",
		bytes.NewBufferString(`[{"requestId":1,"relativeUrl":"clients","method":"POST","body":"{}"}]`))
	batchReq.Header.Set("Authorization", "Bearer "+tok)
	batchResp, err := http.DefaultClient.Do(batchReq)
	if err != nil || batchResp.StatusCode != http.StatusOK {
		t.Fatalf("batch failed: err=%v status=%v", err, batchResp.StatusCode)
	}
	_ = batchResp.Body.Close()

	// Create & execute scheduler job
	jobName := fmt.Sprintf("job-%d", time.Now().UnixNano())
	jobReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/jobs",
		bytes.NewBufferString(fmt.Sprintf(`{"name":"%s","displayName":"Test Job","cronExpression":"0 0 * * *"}`, jobName)))
	jobReq.Header.Set("Authorization", "Bearer "+tok)
	jobResp, err := http.DefaultClient.Do(jobReq)
	if err != nil || jobResp.StatusCode != http.StatusOK {
		t.Fatalf("create job failed: err=%v status=%v", err, jobResp.StatusCode)
	}
	var jr struct{ ResourceID int64 `json:"resourceId"` }
	_ = json.NewDecoder(jobResp.Body).Decode(&jr)
	_ = jobResp.Body.Close()

	execReq, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/v1/jobs/%d?command=executeJob", srv.URL, jr.ResourceID), nil)
	execReq.Header.Set("Authorization", "Bearer "+tok)
	execResp, err := http.DefaultClient.Do(execReq)
	if err != nil || execResp.StatusCode != http.StatusOK {
		t.Fatalf("execute job failed: err=%v status=%v", err, execResp.StatusCode)
	}
	_ = execResp.Body.Close()

	// Place & release COB loan lock
	lockReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/internal/loans/501/place-lock/LOAN_COB_CHUNK_PROCESSING", nil)
	lockReq.Header.Set("Authorization", "Bearer "+tok)
	lockResp, err := http.DefaultClient.Do(lockReq)
	if err != nil || lockResp.StatusCode != http.StatusOK {
		t.Fatalf("place lock failed: err=%v status=%v", err, lockResp.StatusCode)
	}
	_ = lockResp.Body.Close()

	relReq, _ := http.NewRequest(http.MethodDelete, srv.URL+"/v1/internal/loans/501/lock", nil)
	relReq.Header.Set("Authorization", "Bearer "+tok)
	relResp, err := http.DefaultClient.Do(relReq)
	if err != nil || relResp.StatusCode != http.StatusOK {
		t.Fatalf("release lock failed: err=%v status=%v", err, relResp.StatusCode)
	}
	_ = relResp.Body.Close()
}
