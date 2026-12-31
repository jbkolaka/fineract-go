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

	"github.com/jbkolaka/fineract-go/client-organisation/internal/config"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/httpapi"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

const testSecret = "integration-test-secret-at-least-32-bytes"

type testEnv struct {
	t       *testing.T
	handler http.Handler
	store   *postgres.Store
	token   string
	codes   map[string]int64
}

func setup(t *testing.T) *testEnv {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	store, err := postgres.Open(ctx, dbURL)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(store.Close)
	if err := store.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := store.Pool.Exec(ctx,
		`TRUNCATE m_client_non_person, m_client, m_staff, m_code_value, m_code, m_office RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	if _, err := store.Pool.Exec(ctx,
		`INSERT INTO m_office (id, name, hierarchy, opening_date) VALUES (1, 'Head Office', '.', '2000-01-01')`); err != nil {
		t.Fatalf("seed office: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `SELECT setval(pg_get_serial_sequence('m_office', 'id'), 1, true)`); err != nil {
		t.Fatalf("office sequence: %v", err)
	}

	codes := map[string]int64{}
	seedCode := func(codeName string, values ...string) {
		var codeID int32
		if err := store.Pool.QueryRow(ctx, `INSERT INTO m_code (code_name) VALUES ($1) RETURNING id`, codeName).Scan(&codeID); err != nil {
			t.Fatalf("seed code %s: %v", codeName, err)
		}
		for _, v := range values {
			var id int32
			if err := store.Pool.QueryRow(ctx,
				`INSERT INTO m_code_value (code_id, code_value) VALUES ($1, $2) RETURNING id`, codeID, v).Scan(&id); err != nil {
				t.Fatalf("seed code value %s: %v", v, err)
			}
			codes[codeName+"."+v] = int64(id)
		}
	}
	seedCode("Gender", "Male", "Female")
	seedCode("ClientType", "Individual")
	seedCode("ClientClassification", "Regular")
	seedCode("ClientClosureReason", "Client exited")
	seedCode("ClientRejectReason", "Not interested")
	seedCode("ClientWithdrawReason", "Withdrawn by client")
	seedCode("Constitution", "Private Limited")
	seedCode("Main Business Line", "Retail")

	secret := []byte(testSecret)
	token, err := security.SignAccessToken(security.AccessTokenData{
		Username:        "mifos",
		UserID:          1,
		OfficeID:        1,
		OfficeName:      "Head Office",
		OfficeHierarchy: ".",
		Permissions:     []string{"ALL_FUNCTIONS"},
		Authenticated:   true,
		ExpiresAt:       time.Now().Add(time.Hour).Unix(),
	}, secret)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	handler := httpapi.New(config.Config{ListenAddr: ":0", DatabaseURL: dbURL, TokenSecret: testSecret}, store).Handler()
	return &testEnv{t: t, handler: handler, store: store, token: token, codes: codes}
}

func (e *testEnv) requestRaw(method, path, token string, body any) (int, []byte) {
	e.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			e.t.Fatalf("encode body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

func (e *testEnv) request(method, path, token string, body any) (int, map[string]any) {
	e.t.Helper()
	status, raw := e.requestRaw(method, path, token, body)
	var out map[string]any
	if len(raw) > 0 && raw[0] == '{' {
		if err := json.Unmarshal(raw, &out); err != nil {
			e.t.Fatalf("%s %s: decode response %q: %v", method, path, string(raw), err)
		}
	}
	return status, out
}

func asInt64(v any) int64 {
	f, _ := v.(float64)
	return int64(f)
}

func TestOfficeAndClientLifecycle(t *testing.T) {
	e := setup(t)

	// Unauthenticated request is 401; token without CREATE_CLIENT is 403.
	status, _ := e.request(http.MethodGet, "/v1/clients", "", nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", status)
	}
	readOnlyToken, err := security.SignAccessToken(security.AccessTokenData{
		Username: "auditor", UserID: 2, OfficeID: 1, OfficeHierarchy: ".",
		Permissions: []string{"READ_CLIENT"}, Authenticated: true, ExpiresAt: time.Now().Add(time.Hour).Unix(),
	}, []byte(testSecret))
	if err != nil {
		t.Fatalf("sign read-only token: %v", err)
	}
	if status, _ := e.request(http.MethodGet, "/v1/clients", readOnlyToken, nil); status != http.StatusOK {
		t.Fatalf("expected 200 for READ_CLIENT token, got %d", status)
	}
	if status, _ := e.request(http.MethodPost, "/v1/clients", readOnlyToken, map[string]any{"officeId": 1}); status != http.StatusForbidden {
		t.Fatalf("expected 403 for missing CREATE_CLIENT, got %d", status)
	}

	// Create child office.
	status, resp := e.request(http.MethodPost, "/v1/offices", e.token, map[string]any{
		"name": "Branch", "parentId": 1, "openingDate": "01 January 2020",
		"dateFormat": "dd MMMM yyyy", "locale": "en", "externalId": "BR-1",
	})
	if status != http.StatusOK {
		t.Fatalf("create office: status=%d body=%v", status, resp)
	}
	officeID := asInt64(resp["officeId"])
	if officeID != 2 {
		t.Fatalf("expected office id 2, got %d", officeID)
	}
	status, office := e.request(http.MethodGet, fmt.Sprintf("/v1/offices/%d", officeID), e.token, nil)
	if status != http.StatusOK || office["name"] != "Branch" {
		t.Fatalf("get office: status=%d body=%v", status, office)
	}
	status, officesRaw := e.requestRaw(http.MethodGet, "/v1/offices", e.token, nil)
	var offices []map[string]any
	if err := json.Unmarshal(officesRaw, &offices); status != http.StatusOK || err != nil || len(offices) != 2 {
		t.Fatalf("list offices: status=%d err=%v body=%s", status, err, string(officesRaw))
	}

	// Client template lists seeded code values.
	status, tpl := e.request(http.MethodGet, "/v1/clients/template", e.token, nil)
	if status != http.StatusOK {
		t.Fatalf("client template: status=%d body=%v", status, tpl)
	}
	if len(tpl["genderOptions"].([]any)) != 2 {
		t.Fatalf("expected 2 gender options, got %v", tpl["genderOptions"])
	}

	// Create pending individual client with explicit submitted date in the past.
	status, created := e.request(http.MethodPost, "/v1/clients", e.token, map[string]any{
		"officeId": officeID, "firstname": "John", "lastname": "Doe", "legalFormId": 1,
		"active": false, "externalId": "EXT-1",
		"submittedOnDate": "01 January 2020", "dateFormat": "dd MMMM yyyy", "locale": "en",
	})
	if status != http.StatusOK {
		t.Fatalf("create client: status=%d body=%v", status, created)
	}
	clientID := asInt64(created["clientId"])
	status, client := e.request(http.MethodGet, fmt.Sprintf("/v1/clients/%d", clientID), e.token, nil)
	if status != http.StatusOK {
		t.Fatalf("get client: status=%d body=%v", status, client)
	}
	if client["displayName"] != "John Doe" || client["accountNo"] != "000000001" {
		t.Fatalf("unexpected client: %v", client)
	}
	if asInt64(client["status"].(map[string]any)["id"]) != 100 {
		t.Fatalf("expected pending status, got %v", client["status"])
	}

	// List filtered by status and pagination.
	status, list := e.request(http.MethodGet, "/v1/clients?status=pending&limit=1&offset=0&orderBy=displayName&sortOrder=ASC", e.token, nil)
	if status != http.StatusOK {
		t.Fatalf("list clients: status=%d body=%v", status, list)
	}
	if asInt64(list["totalFilteredRecords"]) != 1 || len(list["pageItems"].([]any)) != 1 {
		t.Fatalf("unexpected list: %v", list)
	}
	status, badList := e.request(http.MethodGet, "/v1/clients?status=unknown", e.token, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown status, got %d body=%v", status, badList)
	}

	// External-id lookup and update while pending (before activationDate is set).
	status, byExt := e.request(http.MethodGet, "/v1/clients/external-id/EXT-1", e.token, nil)
	if status != http.StatusOK || byExt["displayName"] != "John Doe" {
		t.Fatalf("get by external id: status=%d body=%v", status, byExt)
	}
	status, resp = e.request(http.MethodPut, "/v1/clients/external-id/EXT-1", e.token, map[string]any{
		"mobileNo": "+123456789",
	})
	if status != http.StatusOK {
		t.Fatalf("update by external id: status=%d body=%v", status, resp)
	}

	// Lifecycle: activate -> close -> reactivate.
	status, resp = e.request(http.MethodPost, fmt.Sprintf("/v1/clients/%d?command=activate", clientID), e.token, map[string]any{
		"activationDate": "10 January 2020", "dateFormat": "dd MMMM yyyy", "locale": "en",
	})
	if status != http.StatusOK {
		t.Fatalf("activate: status=%d body=%v", status, resp)
	}
	status, client = e.request(http.MethodGet, fmt.Sprintf("/v1/clients/%d", clientID), e.token, nil)
	if status != http.StatusOK || asInt64(client["status"].(map[string]any)["id"]) != 300 {
		t.Fatalf("expected active client, got status=%d body=%v", status, client)
	}
	status, resp = e.request(http.MethodPost, fmt.Sprintf("/v1/clients/%d?command=close", clientID), e.token, map[string]any{
		"closureDate": "15 January 2020", "closureReasonId": e.codes["ClientClosureReason.Client exited"],
		"dateFormat": "dd MMMM yyyy", "locale": "en",
	})
	if status != http.StatusOK {
		t.Fatalf("close: status=%d body=%v", status, resp)
	}
	status, resp = e.request(http.MethodPost, fmt.Sprintf("/v1/clients/%d?command=reactivate", clientID), e.token, map[string]any{
		"reactivationDate": "20 January 2020", "dateFormat": "dd MMMM yyyy", "locale": "en",
	})
	if status != http.StatusOK {
		t.Fatalf("reactivate: status=%d body=%v", status, resp)
	}

	// Reject -> undoRejection; withdraw -> undoWithdrawal.
	status, resp = e.request(http.MethodPost, fmt.Sprintf("/v1/clients/%d?command=reject", clientID), e.token, map[string]any{
		"rejectionDate": "25 January 2020", "rejectionReasonId": e.codes["ClientRejectReason.Not interested"],
		"dateFormat": "dd MMMM yyyy", "locale": "en",
	})
	if status != http.StatusOK {
		t.Fatalf("reject: status=%d body=%v", status, resp)
	}
	status, resp = e.request(http.MethodPost, fmt.Sprintf("/v1/clients/%d?command=undoRejection", clientID), e.token, map[string]any{
		"reopenedDate": "26 January 2020", "dateFormat": "dd MMMM yyyy", "locale": "en",
	})
	if status != http.StatusOK {
		t.Fatalf("undoRejection: status=%d body=%v", status, resp)
	}
	status, resp = e.request(http.MethodPost, fmt.Sprintf("/v1/clients/%d?command=withdraw", clientID), e.token, map[string]any{
		"withdrawalDate": "27 January 2020", "withdrawalReasonId": e.codes["ClientWithdrawReason.Withdrawn by client"],
		"dateFormat": "dd MMMM yyyy", "locale": "en",
	})
	if status != http.StatusOK {
		t.Fatalf("withdraw: status=%d body=%v", status, resp)
	}
	status, resp = e.request(http.MethodPost, fmt.Sprintf("/v1/clients/%d?command=undoWithdrawal", clientID), e.token, map[string]any{
		"reopenedDate": "28 January 2020", "dateFormat": "dd MMMM yyyy", "locale": "en",
	})
	if status != http.StatusOK {
		t.Fatalf("undoWithdrawal: status=%d body=%v", status, resp)
	}

	// Delete pending client.
	status, resp = e.request(http.MethodDelete, fmt.Sprintf("/v1/clients/%d", clientID), e.token, nil)
	if status != http.StatusOK {
		t.Fatalf("delete: status=%d body=%v", status, resp)
	}
	status, _ = e.request(http.MethodGet, fmt.Sprintf("/v1/clients/%d", clientID), e.token, nil)
	if status != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d", status)
	}

	// Entity client with non-person details.
	status, resp = e.request(http.MethodPost, "/v1/clients", e.token, map[string]any{
		"officeId": officeID, "fullname": "Acme Ltd", "legalFormId": 2, "active": false,
		"submittedOnDate": "01 January 2020", "dateFormat": "dd MMMM yyyy", "locale": "en",
		"clientNonPersonDetails": map[string]any{
			"constitutionId":         e.codes["Constitution.Private Limited"],
			"mainBusinessLineId":     e.codes["Main Business Line.Retail"],
			"incorpNumber":           "REG-123",
			"incorpValidityTillDate": "01 January 2030",
			"remarks":                "ok",
			"dateFormat":             "dd MMMM yyyy",
			"locale":                 "en",
		},
	})
	if status != http.StatusOK {
		t.Fatalf("create entity client: status=%d body=%v", status, resp)
	}
	entityID := asInt64(resp["clientId"])
	status, entity := e.request(http.MethodGet, fmt.Sprintf("/v1/clients/%d", entityID), e.token, nil)
	if status != http.StatusOK {
		t.Fatalf("get entity: status=%d body=%v", status, entity)
	}
	np, ok := entity["clientNonPersonDetails"].(map[string]any)
	if !ok || np["incorpNumber"] != "REG-123" {
		t.Fatalf("missing non person details: %v", entity)
	}
}
