package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jbkolaka/fineract-go/accounting/internal/config"
	"github.com/jbkolaka/fineract-go/accounting/internal/httpapi"
	"github.com/jbkolaka/fineract-go/accounting/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

const testSecret = "integration-test-secret-at-least-32-bytes"

type testEnv struct {
	t       *testing.T
	handler http.Handler
	store   *postgres.Store
	token   string
	tags    map[string]int64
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
	if _, err := store.Pool.Exec(ctx, `TRUNCATE acc_rule_tags, acc_accounting_rule, acc_gl_financial_activity_account,
		acc_gl_journal_entry, acc_gl_closure, acc_product_mapping, acc_gl_account, m_payment_detail,
		m_payment_type, m_appuser, m_office, m_code_value RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	if _, err := store.Pool.Exec(ctx,
		`INSERT INTO m_office (id, name, hierarchy, opening_date) VALUES (1, 'Head Office', '.', '2000-01-01')`); err != nil {
		t.Fatalf("seed office: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `SELECT setval(pg_get_serial_sequence('m_office', 'id'), 1, true)`); err != nil {
		t.Fatalf("office sequence: %v", err)
	}
	if _, err := store.Pool.Exec(ctx,
		`INSERT INTO m_appuser (id, username, office_id) VALUES (1, 'mifos', 1)`); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `SELECT setval(pg_get_serial_sequence('m_appuser', 'id'), 1, true)`); err != nil {
		t.Fatalf("user sequence: %v", err)
	}
	tags := map[string]int64{}
	seedTag := func(codeName, value string) {
		var codeID int32
		if err := store.Pool.QueryRow(ctx, `SELECT id FROM m_code WHERE code_name = $1`, codeName).Scan(&codeID); err != nil {
			t.Fatalf("find code %s: %v", codeName, err)
		}
		var id int32
		if err := store.Pool.QueryRow(ctx,
			`INSERT INTO m_code_value (code_id, code_value) VALUES ($1, $2) RETURNING id`, codeID, value).Scan(&id); err != nil {
			t.Fatalf("seed tag %s: %v", value, err)
		}
		tags[codeName+"."+value] = int64(id)
	}
	seedTag("AssetAccountTags", "Cash")
	seedTag("LiabilityAccountTags", "Payable")
	seedTag("EquityAccountTags", "Capital")
	seedTag("IncomeAccountTags", "Fees")
	seedTag("ExpenseAccountTags", "Operating")

	token, err := security.SignAccessToken(security.AccessTokenData{
		Username:        "mifos",
		UserID:          1,
		OfficeID:        1,
		OfficeName:      "Head Office",
		OfficeHierarchy: ".",
		Permissions:     []string{"ALL_FUNCTIONS"},
		Authenticated:   true,
		ExpiresAt:       time.Now().Add(time.Hour).Unix(),
	}, []byte(testSecret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	handler := httpapi.New(config.Config{ListenAddr: ":0", DatabaseURL: dbURL, TokenSecret: testSecret}, store).Handler()
	return &testEnv{t: t, handler: handler, store: store, token: token, tags: tags}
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

func errorCode(resp map[string]any) string {
	if errorsList, ok := resp["errors"].([]any); ok && len(errorsList) > 0 {
		if first, ok := errorsList[0].(map[string]any); ok {
			if code, ok := first["userMessageGlobalisationCode"].(string); ok {
				return code
			}
		}
	}
	code, _ := resp["userMessageGlobalisationCode"].(string)
	return code
}

func TestAccountingLifecycle(t *testing.T) {
	e := setup(t)

	// Auth and permission checks.
	if status, _ := e.request(http.MethodGet, "/v1/glaccounts", "", nil); status != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", status)
	}
	readToken, err := security.SignAccessToken(security.AccessTokenData{
		Username: "auditor", UserID: 2, OfficeID: 1, OfficeHierarchy: ".",
		Permissions: []string{"READ_GLACCOUNT"}, Authenticated: true, ExpiresAt: time.Now().Add(time.Hour).Unix(),
	}, []byte(testSecret))
	if err != nil {
		t.Fatalf("sign read token: %v", err)
	}
	if status, _ := e.request(http.MethodGet, "/v1/glaccounts", readToken, nil); status != http.StatusOK {
		t.Fatalf("expected 200 for READ_GLACCOUNT token, got %d", status)
	}
	if status, _ := e.request(http.MethodPost, "/v1/glaccounts", readToken, map[string]any{"name": "Denied"}); status != http.StatusForbidden {
		t.Fatalf("expected 403 for missing CREATE_GLACCOUNT, got %d", status)
	}

	// GL accounts: create asset, liability, tagged asset and tagged liability.
	createAccount := func(name, code string, typ, usage int, manual bool, tagID *int64) int64 {
		body := map[string]any{
			"name": name, "glCode": code, "type": typ, "usage": usage,
			"manualEntriesAllowed": manual, "disabled": false,
		}
		if tagID != nil {
			body["tagId"] = *tagID
		}
		status, resp := e.request(http.MethodPost, "/v1/glaccounts", e.token, body)
		if status != http.StatusOK {
			t.Fatalf("create GL account %s: status=%d body=%v", name, status, resp)
		}
		return asInt64(resp["resourceId"])
	}
	assetID := createAccount("Cash", "1001", 1, 1, true, nil)
	liabilityID := createAccount("Payable", "2001", 2, 1, true, nil)
	taggedAssetID := createAccount("Tagged Cash", "1002", 1, 1, true, ptr(e.tags["AssetAccountTags.Cash"]))
	taggedLiabilityID := createAccount("Tagged Payable", "2002", 2, 1, true, ptr(e.tags["LiabilityAccountTags.Payable"]))

	status, account := e.request(http.MethodGet, "/v1/glaccounts/"+itoa(assetID), e.token, nil)
	if status != http.StatusOK || account["glCode"] != "1001" {
		t.Fatalf("get GL account: status=%d body=%v", status, account)
	}
	status, accountsRaw := e.requestRaw(http.MethodGet, "/v1/glaccounts?type=1", e.token, nil)
	var accounts []map[string]any
	if err := json.Unmarshal(accountsRaw, &accounts); status != http.StatusOK || err != nil || len(accounts) != 2 {
		t.Fatalf("list GL accounts: status=%d err=%v body=%s", status, err, string(accountsRaw))
	}
	status, resp := e.request(http.MethodPut, "/v1/glaccounts/"+itoa(assetID), e.token, map[string]any{"name": "Cash on Hand"})
	if status != http.StatusOK || resp["changes"] == nil {
		t.Fatalf("update GL account: status=%d body=%v", status, resp)
	}

	// Financial activity account mapping.
	status, resp = e.request(http.MethodPost, "/v1/financialactivityaccounts", e.token, map[string]any{
		"financialActivityId": 100, "glAccountId": assetID,
	})
	if status != http.StatusOK {
		t.Fatalf("create financial activity mapping: status=%d body=%v", status, resp)
	}
	mappingID := asInt64(resp["resourceId"])
	status, resp = e.request(http.MethodPost, "/v1/financialactivityaccounts", e.token, map[string]any{
		"financialActivityId": 200, "glAccountId": assetID,
	})
	if status != http.StatusForbidden {
		t.Fatalf("expected 403 for mismatched financial activity account type, got %d body=%v", status, resp)
	}
	status, template := e.request(http.MethodGet, "/v1/financialactivityaccounts/template", e.token, nil)
	if status != http.StatusOK || len(template["financialActivityOptions"].([]any)) != 7 {
		t.Fatalf("financial activity template: status=%d body=%v", status, template)
	}
	status, resp = e.request(http.MethodPut, "/v1/financialactivityaccounts/"+itoa(mappingID), e.token, map[string]any{
		"glAccountId": taggedAssetID,
	})
	if status != http.StatusOK {
		t.Fatalf("update financial activity mapping: status=%d body=%v", status, resp)
	}

	// Accounting rules: direct-account rule and tag rule.
	status, resp = e.request(http.MethodPost, "/v1/accountingrules", e.token, map[string]any{
		"name": "Direct Rule", "officeId": 1, "accountToDebit": assetID, "accountToCredit": liabilityID,
		"description": "direct",
	})
	if status != http.StatusOK {
		t.Fatalf("create accounting rule: status=%d body=%v", status, resp)
	}
	directRuleID := asInt64(resp["resourceId"])
	status, resp = e.request(http.MethodPost, "/v1/accountingrules", e.token, map[string]any{
		"name": "Tag Rule", "officeId": 1,
		"debitTags":  []string{itoa(e.tags["AssetAccountTags.Cash"])},
		"creditTags": []string{itoa(e.tags["LiabilityAccountTags.Payable"])},
	})
	if status != http.StatusOK {
		t.Fatalf("create tag accounting rule: status=%d body=%v", status, resp)
	}
	tagRuleID := asInt64(resp["resourceId"])
	status, rule := e.request(http.MethodGet, "/v1/accountingrules/"+itoa(directRuleID), e.token, nil)
	if status != http.StatusOK || rule["name"] != "Direct Rule" {
		t.Fatalf("get accounting rule: status=%d body=%v", status, rule)
	}
	status, tagRule := e.request(http.MethodGet, "/v1/accountingrules/"+itoa(tagRuleID), e.token, nil)
	if status != http.StatusOK || len(tagRule["debitTags"].([]any)) != 1 {
		t.Fatalf("get tag accounting rule: status=%d body=%v", status, tagRule)
	}
	status, rulesRaw := e.requestRaw(http.MethodGet, "/v1/accountingrules?associations=all", e.token, nil)
	var rules []map[string]any
	if err := json.Unmarshal(rulesRaw, &rules); status != http.StatusOK || err != nil || len(rules) != 2 {
		t.Fatalf("list accounting rules: status=%d err=%v body=%s", status, err, string(rulesRaw))
	}

	// Journal entry creation (manual).
	date := time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02")
	journalBody := func(debits, credits []map[string]any) map[string]any {
		return map[string]any{
			"officeId": 1, "transactionDate": date, "dateFormat": "yyyy-MM-dd", "locale": "en",
			"currencyCode": "USD", "comments": "manual entry", "referenceNumber": "REF-1",
			"debits": debits, "credits": credits,
		}
	}
	status, resp = e.request(http.MethodPost, "/v1/journalentries", e.token, journalBody(
		[]map[string]any{{"glAccountId": assetID, "amount": 100, "comments": "debit line"}},
		[]map[string]any{{"glAccountId": liabilityID, "amount": 100}},
	))
	if status != http.StatusOK {
		t.Fatalf("create journal entry: status=%d body=%v", status, resp)
	}
	txID := resp["transactionId"].(string)
	if txID == "" {
		t.Fatalf("expected transactionId, got %v", resp)
	}
	status, errResp := e.request(http.MethodPost, "/v1/journalentries", e.token, journalBody(
		[]map[string]any{{"glAccountId": assetID, "amount": 100}},
		[]map[string]any{{"glAccountId": liabilityID, "amount": 90}},
	))
	if status != http.StatusForbidden || errorCode(errResp) != "error.msg.glJournalEntry.invalid.mismatch.debits.credits" {
		t.Fatalf("expected mismatch error, status=%d body=%v", status, errResp)
	}

	// Journal entry creation using a direct accounting rule.
	status, resp = e.request(http.MethodPost, "/v1/journalentries", e.token, map[string]any{
		"officeId": 1, "transactionDate": date, "dateFormat": "yyyy-MM-dd", "locale": "en",
		"currencyCode": "USD", "accountingRule": directRuleID,
		"debits":  []map[string]any{{"glAccountId": assetID, "amount": 25}},
		"credits": []map[string]any{{"glAccountId": liabilityID, "amount": 25}},
	})
	if status != http.StatusOK {
		t.Fatalf("create journal entry from rule: status=%d body=%v", status, resp)
	}
	ruleTxID := resp["transactionId"].(string)

	// Journal entry creation using a tag accounting rule.
	status, resp = e.request(http.MethodPost, "/v1/journalentries", e.token, map[string]any{
		"officeId": 1, "transactionDate": date, "dateFormat": "yyyy-MM-dd", "locale": "en",
		"currencyCode": "USD", "accountingRule": tagRuleID,
		"debits":  []map[string]any{{"glAccountId": taggedAssetID, "amount": 10}},
		"credits": []map[string]any{{"glAccountId": taggedLiabilityID, "amount": 10}},
	})
	if status != http.StatusOK {
		t.Fatalf("create journal entry from tag rule: status=%d body=%v", status, resp)
	}

	// List and get journal entries.
	status, listRaw := e.requestRaw(http.MethodGet, "/v1/journalentries?transactionId="+txID, e.token, nil)
	var list map[string]any
	if err := json.Unmarshal(listRaw, &list); status != http.StatusOK || err != nil {
		t.Fatalf("list journal entries: status=%d err=%v body=%s", status, err, string(listRaw))
	}
	items := list["pageItems"].([]any)
	if len(items) != 2 || asInt64(list["totalFilteredRecords"]) != 2 {
		t.Fatalf("expected 2 journal entries for transaction, got %v", list)
	}
	entryID := asInt64(items[0].(map[string]any)["id"])
	status, entry := e.request(http.MethodGet, "/v1/journalentries/"+itoa(entryID)+"?runningBalance=true&transactionDetails=true", e.token, nil)
	if status != http.StatusOK || entry["transactionId"] != txID {
		t.Fatalf("get journal entry: status=%d body=%v", status, entry)
	}

	// Reverse journal entry.
	status, resp = e.request(http.MethodPost, "/v1/journalentries/"+txID+"?command=reverse", e.token, map[string]any{"comments": "reversal"})
	if status != http.StatusOK || resp["transactionId"] == "" {
		t.Fatalf("reverse journal entry: status=%d body=%v", status, resp)
	}
	status, entry = e.request(http.MethodGet, "/v1/journalentries/"+itoa(entryID), e.token, nil)
	if status != http.StatusOK || entry["reversed"] != true {
		t.Fatalf("expected reversed entry, status=%d body=%v", status, entry)
	}

	// GL closure: create, list, update, then check closed-period rule.
	closingDate := date
	status, resp = e.request(http.MethodPost, "/v1/glclosures", e.token, map[string]any{
		"officeId": 1, "closingDate": closingDate, "dateFormat": "yyyy-MM-dd", "locale": "en", "comments": "Month end",
	})
	if status != http.StatusOK {
		t.Fatalf("create closure: status=%d body=%v", status, resp)
	}
	closureID := asInt64(resp["resourceId"])
	status, closuresRaw := e.requestRaw(http.MethodGet, "/v1/glclosures?officeId=1", e.token, nil)
	var closures []map[string]any
	if err := json.Unmarshal(closuresRaw, &closures); status != http.StatusOK || err != nil || len(closures) != 1 {
		t.Fatalf("list closures: status=%d err=%v body=%s", status, err, string(closuresRaw))
	}
	status, resp = e.request(http.MethodPut, "/v1/glclosures/"+itoa(closureID), e.token, map[string]any{"comments": "Month end updated"})
	if status != http.StatusOK {
		t.Fatalf("update closure: status=%d body=%v", status, resp)
	}
	status, errResp = e.request(http.MethodPost, "/v1/journalentries", e.token, map[string]any{
		"officeId": 1, "transactionDate": closingDate, "dateFormat": "yyyy-MM-dd", "locale": "en",
		"currencyCode": "USD",
		"debits":       []map[string]any{{"glAccountId": assetID, "amount": 5}},
		"credits":      []map[string]any{{"glAccountId": liabilityID, "amount": 5}},
	})
	if status != http.StatusForbidden || errorCode(errResp) != "error.msg.glJournalEntry.invalid.accounting.closed" {
		t.Fatalf("expected accounting closed error, status=%d body=%v", status, errResp)
	}
	status, resp = e.request(http.MethodDelete, "/v1/glclosures/"+itoa(closureID), e.token, nil)
	if status != http.StatusOK {
		t.Fatalf("delete closure: status=%d body=%v", status, resp)
	}

	// Delete tag rule and financial activity mapping.
	if status, resp = e.request(http.MethodDelete, "/v1/accountingrules/"+itoa(tagRuleID), e.token, nil); status != http.StatusOK {
		t.Fatalf("delete tag rule: status=%d body=%v", status, resp)
	}
	if status, resp = e.request(http.MethodDelete, "/v1/financialactivityaccounts/"+itoa(mappingID), e.token, nil); status != http.StatusOK {
		t.Fatalf("delete financial activity mapping: status=%d body=%v", status, resp)
	}

	// GL account with journal entries cannot be deleted.
	if status, resp = e.request(http.MethodDelete, "/v1/glaccounts/"+itoa(assetID), e.token, nil); status != http.StatusForbidden {
		t.Fatalf("expected 403 deleting GL account with transactions, got %d body=%v", status, resp)
	}
	_ = ruleTxID
}

func ptr(v int64) *int64 { return &v }

func itoa(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
