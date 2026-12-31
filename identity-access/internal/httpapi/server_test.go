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

	"github.com/jbkolaka/fineract-go/identity-access/internal/config"
	"github.com/jbkolaka/fineract-go/identity-access/internal/httpapi"
	idsec "github.com/jbkolaka/fineract-go/identity-access/internal/infrastructure/security"
	"github.com/jbkolaka/fineract-go/identity-access/internal/store/postgres"
)

const testSecret = "integration-test-secret-at-least-32-bytes-long"

type testEnv struct {
	t       *testing.T
	handler http.Handler
	store   *postgres.Store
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
	if _, err := store.Pool.Exec(ctx, `TRUNCATE m_appuser_previous_password, m_appuser_role, m_role_permission, m_appuser, m_role, m_permission, m_staff, m_office RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `INSERT INTO m_office (id, name, hierarchy, opening_date) VALUES (1, 'Head Office', '.', '2000-01-01')`); err != nil {
		t.Fatalf("seed office: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `INSERT INTO m_staff (id, office_id, firstname, lastname, display_name, is_loan_officer, is_active, joining_date, organisational_role_enum) VALUES (1, 1, 'Admin', 'User', 'Admin User', false, true, '2000-01-01', 200)`); err != nil {
		t.Fatalf("seed staff: %v", err)
	}
	perms := []string{"ALL_FUNCTIONS", "READ_USER", "CREATE_USER", "UPDATE_USER", "DELETE_USER", "CHANGEPWD_USER", "READ_ROLE", "CREATE_ROLE", "UPDATE_ROLE", "DELETE_ROLE", "ENABLE_ROLE", "DISABLE_ROLE", "PERMISSIONS_ROLE", "READ_PERMISSION", "UPDATE_PERMISSION"}
	for _, c := range perms {
		if _, err := store.Pool.Exec(ctx, `INSERT INTO m_permission (grouping, code, entity_name, action_name, can_maker_checker) VALUES ('special', $1, 'X', 'X', false)`, c); err != nil {
			t.Fatalf("seed perm %s: %v", c, err)
		}
	}
	if _, err := store.Pool.Exec(ctx, `INSERT INTO m_role (id, name, description, is_disabled) VALUES (1, 'Super', 'super', false)`); err != nil {
		t.Fatalf("seed role: %v", err)
	}
	rows, err := store.Pool.Query(ctx, `SELECT id FROM m_permission`)
	if err != nil {
		t.Fatalf("list perms: %v", err)
	}
	for rows.Next() {
		var pid int64
		if err := rows.Scan(&pid); err != nil {
			t.Fatalf("scan perm: %v", err)
		}
		if _, err := store.Pool.Exec(ctx, `INSERT INTO m_role_permission (role_id, permission_id) VALUES (1, $1)`, pid); err != nil {
			t.Fatalf("seed role perm: %v", err)
		}
	}
	rows.Close()
	pwd, err := idsec.EncodePassword("password")
	if err != nil {
		t.Fatalf("encode pwd: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `INSERT INTO m_appuser (id, office_id, staff_id, username, firstname, lastname, email, password, nonexpired, nonlocked, nonexpired_credentials, enabled, firsttime_login_remaining, is_deleted, last_time_password_updated, password_never_expires, cannot_change_password, password_reset_required, is_login_retries_enabled, is_password_reset_enabled) VALUES (1, 1, 1, 'mifos', 'Admin', 'User', 'a@b.com', $1, true, true, true, true, false, false, CURRENT_DATE, false, false, false, true, true)`, pwd); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `INSERT INTO m_appuser_role (appuser_id, role_id) VALUES (1, 1)`); err != nil {
		t.Fatalf("seed user role: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `SELECT setval(pg_get_serial_sequence('m_office','id'), 1, true)`); err != nil {
		t.Fatalf("seq office: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `SELECT setval(pg_get_serial_sequence('m_staff','id'), 1, true)`); err != nil {
		t.Fatalf("seq staff: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `SELECT setval(pg_get_serial_sequence('m_role','id'), 1, true)`); err != nil {
		t.Fatalf("seq role: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `SELECT setval(pg_get_serial_sequence('m_permission','id'), 100, true)`); err != nil {
		t.Fatalf("seq perm: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `SELECT setval(pg_get_serial_sequence('m_appuser','id'), 1, true)`); err != nil {
		t.Fatalf("seq user: %v", err)
	}

	cfg := config.Config{ListenAddr: ":0", DatabaseURL: dbURL, TokenSecret: testSecret, AccessTokenTTL: time.Hour, MaxLoginRetries: 3}
	handler := httpapi.New(cfg, store).Handler()
	return &testEnv{t: t, handler: handler, store: store}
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

func TestIdentityAccess(t *testing.T) {
	e := setup(t)

	// bad creds
	status, _ := e.request(http.MethodPost, "/v1/authentication", "", map[string]any{"username": "mifos", "password": "wrong"})
	if status != http.StatusUnauthorized {
		t.Fatalf("expected 401 bad creds, got %d", status)
	}

	// login
	status, resp := e.request(http.MethodPost, "/v1/authentication", "", map[string]any{"username": "mifos", "password": "password"})
	if status != http.StatusOK {
		t.Fatalf("login status=%d body=%v", status, resp)
	}
	token := resp["access_token"].(string)
	if token == "" {
		t.Fatalf("no access_token")
	}

	// unauth
	status, _ = e.request(http.MethodGet, "/v1/users", "", nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", status)
	}

	// list users
	status, _ = e.request(http.MethodGet, "/v1/users", token, nil)
	if status != http.StatusOK {
		t.Fatalf("list users status=%d", status)
	}

	// retrieve user template
	status, resp = e.request(http.MethodGet, "/v1/users/1?template=true", token, nil)
	if status != http.StatusOK {
		t.Fatalf("get user status=%d body=%v", status, resp)
	}

	// create user
	status, resp = e.request(http.MethodPost, "/v1/users", token, map[string]any{
		"username": "newuser", "firstname": "New", "lastname": "User", "email": "n@b.com",
		"officeId": 1, "roles": []any{1}, "sendPasswordToEmail": false, "password": "password", "repeatPassword": "password",
	})
	if status != http.StatusOK {
		t.Fatalf("create user status=%d body=%v", status, resp)
	}
	newUserID := asInt64(resp["resourceId"])

	// change password
	status, resp = e.request(http.MethodPost, fmt.Sprintf("/v1/users/%d/pwd", newUserID), token, map[string]any{
		"password": "password2", "repeatPassword": "password2",
	})
	if status != http.StatusOK {
		t.Fatalf("change pwd status=%d body=%v", status, resp)
	}

	// roles
	status, resp = e.request(http.MethodPost, "/v1/roles", token, map[string]any{"name": "R2", "description": "desc"})
	if status != http.StatusOK {
		t.Fatalf("create role status=%d body=%v", status, resp)
	}
	roleID := asInt64(resp["resourceId"])
	status, resp = e.request(http.MethodGet, fmt.Sprintf("/v1/roles/%d", roleID), token, nil)
	if status != http.StatusOK {
		t.Fatalf("get role status=%d body=%v", status, resp)
	}
	status, resp = e.request(http.MethodPut, fmt.Sprintf("/v1/roles/%d", roleID), token, map[string]any{"name": "R2x", "description": "desc2"})
	if status != http.StatusOK {
		t.Fatalf("update role status=%d body=%v", status, resp)
	}
	status, resp = e.request(http.MethodGet, fmt.Sprintf("/v1/roles/%d/permissions", roleID), token, nil)
	if status != http.StatusOK {
		t.Fatalf("get role perms status=%d body=%v", status, resp)
	}
	status, resp = e.request(http.MethodPut, fmt.Sprintf("/v1/roles/%d/permissions", roleID), token, map[string]any{"permissions": map[string]any{"READ_USER": true}})
	if status != http.StatusOK {
		t.Fatalf("update role perms status=%d body=%v", status, resp)
	}
	status, resp = e.request(http.MethodPost, fmt.Sprintf("/v1/roles/%d?command=disable", roleID), token, nil)
	if status != http.StatusOK {
		t.Fatalf("disable role status=%d body=%v", status, resp)
	}
	status, resp = e.request(http.MethodPost, fmt.Sprintf("/v1/roles/%d?command=enable", roleID), token, nil)
	if status != http.StatusOK {
		t.Fatalf("enable role status=%d body=%v", status, resp)
	}
	status, resp = e.request(http.MethodDelete, fmt.Sprintf("/v1/roles/%d", roleID), token, nil)
	if status != http.StatusOK {
		t.Fatalf("delete role status=%d body=%v", status, resp)
	}

	// permissions
	status, resp = e.request(http.MethodGet, "/v1/permissions?makerCheckerable=true", token, nil)
	if status != http.StatusOK {
		t.Fatalf("list perms status=%d body=%v", status, resp)
	}
}
