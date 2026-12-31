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

	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/loan/internal/config"
	"github.com/jbkolaka/fineract-go/loan/internal/httpapi"
	"github.com/jbkolaka/fineract-go/loan/internal/store/postgres"
)

const testSecret = "integration-test-secret-at-least-32-bytes"

type testEnv struct {
	t       *testing.T
	handler http.Handler
	store   *postgres.Store
	token   string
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
	if _, err := store.Pool.Exec(ctx, `TRUNCATE m_product_loan, m_fund, m_loan, m_loan_repayment_schedule, m_loan_transaction RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `INSERT INTO m_fund (id, name, external_id) VALUES (1, 'Main Fund', 'FUND-1')`); err != nil {
		t.Fatalf("seed fund: %v", err)
	}
	if _, err := store.Pool.Exec(ctx, `SELECT setval(pg_get_serial_sequence('m_fund', 'id'), 1, true)`); err != nil {
		t.Fatalf("fund sequence: %v", err)
	}
	token, err := security.SignAccessToken(security.AccessTokenData{
		Username: "mifos", UserID: 1, OfficeID: 1, OfficeName: "Head Office", OfficeHierarchy: ".",
		Permissions: []string{"ALL_FUNCTIONS"}, Authenticated: true, ExpiresAt: time.Now().Add(time.Hour).Unix(),
	}, []byte(testSecret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	handler := httpapi.New(config.Config{ListenAddr: ":0", DatabaseURL: dbURL, TokenSecret: testSecret}, store).Handler()
	return &testEnv{t: t, handler: handler, store: store, token: token}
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

func itoa(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func asFloat(v any) float64 {
	f, _ := v.(float64)
	return f
}

func validCreateBody() map[string]any {
	return map[string]any{
		"name": "Personal Loan", "shortName": "PL", "description": "Personal loan product",
		"externalId": "LP-001", "fundId": 1,
		"includeInBorrowerCycle": false, "useBorrowerCycle": false,
		"currencyCode": "USD", "digitsAfterDecimal": 2, "inMultiplesOf": 1,
		"principal": 10000, "minPrincipal": 1000, "maxPrincipal": 50000,
		"numberOfRepayments": 12, "minNumberOfRepayments": 12, "maxNumberOfRepayments": 12,
		"repaymentEvery": 1, "repaymentFrequencyType": 2,
		"interestRatePerPeriod": 2, "minInterestRatePerPeriod": 1, "maxInterestRatePerPeriod": 5,
		"interestRateFrequencyType": 2, "amortizationType": 1, "interestType": 0,
		"interestCalculationPeriodType":     1,
		"transactionProcessingStrategyCode": "mifos-standard-strategy",
		"accountingRule":                    1, "isInterestRecalculationEnabled": false,
		"daysInYearType": 365, "daysInMonthType": 30,
		"graceOnPrincipalPayment": 0, "graceOnInterestPayment": 0, "graceOnInterestCharged": 0,
		"graceOnArrearsAgeing": 0, "overdueDaysForNPA": 30,
		"allowPartialPeriodInterestCalculation": true,
	}
}

func TestLoanProductLifecycle(t *testing.T) {
	e := setup(t)

	// Auth and permission checks.
	if status, _ := e.request(http.MethodGet, "/v1/loanproducts", "", nil); status != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", status)
	}
	readToken, err := security.SignAccessToken(security.AccessTokenData{
		Username: "auditor", UserID: 2, OfficeID: 1, OfficeHierarchy: ".",
		Permissions: []string{"READ_LOANPRODUCT"}, Authenticated: true, ExpiresAt: time.Now().Add(time.Hour).Unix(),
	}, []byte(testSecret))
	if err != nil {
		t.Fatalf("sign read token: %v", err)
	}
	if status, _ := e.request(http.MethodGet, "/v1/loanproducts", readToken, nil); status != http.StatusOK {
		t.Fatalf("expected 200 for READ_LOANPRODUCT token, got %d", status)
	}
	if status, _ := e.request(http.MethodPost, "/v1/loanproducts", readToken, validCreateBody()); status != http.StatusForbidden {
		t.Fatalf("expected 403 for missing CREATE_LOANPRODUCT, got %d", status)
	}

	// Template options.
	status, template := e.request(http.MethodGet, "/v1/loanproducts/template", e.token, nil)
	if status != http.StatusOK || len(template["fundOptions"].([]any)) != 1 ||
		len(template["transactionProcessingStrategyOptions"].([]any)) != 10 ||
		len(template["repaymentFrequencyTypeOptions"].([]any)) != 5 {
		t.Fatalf("template: status=%d body=%v", status, template)
	}
	if status, resp := e.request(http.MethodGet, "/v1/loanproducts/template?isProductMixTemplate=true", e.token, nil); status != http.StatusNotImplemented {
		t.Fatalf("expected 501 for product mix template, got %d body=%v", status, resp)
	}

	// Validation errors.
	bad := validCreateBody()
	delete(bad, "currencyCode")
	status, resp := e.request(http.MethodPost, "/v1/loanproducts", e.token, bad)
	if status != http.StatusBadRequest || errorCode(resp) != "validation.msg.loanproduct.currencyCode.cannot.be.blank" {
		t.Fatalf("expected validation error for missing currencyCode, status=%d body=%v", status, resp)
	}
	bad = validCreateBody()
	bad["repaymentFrequencyType"] = 5
	if status, resp = e.request(http.MethodPost, "/v1/loanproducts", e.token, bad); status != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid repaymentFrequencyType, status=%d body=%v", status, resp)
	}
	bad = validCreateBody()
	bad["transactionProcessingStrategyCode"] = "missing-strategy"
	if status, resp = e.request(http.MethodPost, "/v1/loanproducts", e.token, bad); status != http.StatusNotFound ||
		errorCode(resp) != "error.msg.transactions.processing.strategy.code.invalid" {
		t.Fatalf("expected 404 for missing strategy, status=%d body=%v", status, resp)
	}
	bad = validCreateBody()
	bad["startDate"] = "2026-02-01"
	bad["closeDate"] = "2026-01-01"
	bad["dateFormat"] = "yyyy-MM-dd"
	bad["locale"] = "en"
	if status, resp = e.request(http.MethodPost, "/v1/loanproducts", e.token, bad); status != http.StatusForbidden ||
		errorCode(resp) != "error.msg.loan.product.close.date.cannot.be.before.start.date.close.date" {
		t.Fatalf("expected close date rule error, status=%d body=%v", status, resp)
	}
	bad = validCreateBody()
	delete(bad, "unknownField")
	bad["unknownField"] = "x"
	if status, resp = e.request(http.MethodPost, "/v1/loanproducts", e.token, bad); status != http.StatusBadRequest ||
		errorCode(resp) != "error.msg.parameter.unsupported" {
		t.Fatalf("expected unsupported parameter error, status=%d body=%v", status, resp)
	}

	// Create.
	status, resp = e.request(http.MethodPost, "/v1/loanproducts", e.token, validCreateBody())
	if status != http.StatusOK {
		t.Fatalf("create loan product: status=%d body=%v", status, resp)
	}
	productID := asInt64(resp["resourceId"])
	if productID == 0 {
		t.Fatalf("expected resourceId, got %v", resp)
	}

	// Get by id.
	status, product := e.request(http.MethodGet, "/v1/loanproducts/"+itoa(productID), e.token, nil)
	if status != http.StatusOK || product["name"] != "Personal Loan" || product["shortName"] != "PL" ||
		asInt64(product["principal"]) != 10000 || asInt64(product["annualInterestRate"]) != 24 ||
		product["fundName"] != "Main Fund" || product["transactionProcessingStrategyName"] != "Penalties, Fees, Interest, Principal order" {
		t.Fatalf("get loan product: status=%d body=%v", status, product)
	}
	if curr := product["currency"].(map[string]any); curr["code"] != "USD" || asInt64(curr["decimalPlaces"]) != 2 {
		t.Fatalf("unexpected currency: %v", curr)
	}
	if freq := product["repaymentFrequencyType"].(map[string]any); asInt64(freq["id"]) != 2 || freq["value"] != "Months" {
		t.Fatalf("unexpected repaymentFrequencyType: %v", freq)
	}
	if status, product = e.request(http.MethodGet, "/v1/loanproducts/"+itoa(productID)+"?template=true", e.token, nil); status != http.StatusOK ||
		product["name"] != "Personal Loan" || len(product["repaymentStartDateTypeOptions"].([]any)) != 2 {
		t.Fatalf("get loan product with template: status=%d body=%v", status, product)
	}

	// Get by external id and list.
	status, byExternal := e.request(http.MethodGet, "/v1/loanproducts/external-id/LP-001", e.token, nil)
	if status != http.StatusOK || asInt64(byExternal["id"]) != productID {
		t.Fatalf("get by external id: status=%d body=%v", status, byExternal)
	}
	status, listRaw := e.requestRaw(http.MethodGet, "/v1/loanproducts", e.token, nil)
	var products []map[string]any
	if err := json.Unmarshal(listRaw, &products); status != http.StatusOK || err != nil || len(products) != 1 {
		t.Fatalf("list loan products: status=%d err=%v body=%s", status, err, string(listRaw))
	}

	// Duplicate checks.
	if status, resp = e.request(http.MethodPost, "/v1/loanproducts", e.token, validCreateBody()); status != http.StatusForbidden ||
		errorCode(resp) != "error.msg.product.loan.duplicate.name" {
		t.Fatalf("expected duplicate name error, status=%d body=%v", status, resp)
	}
	dupShort := validCreateBody()
	dupShort["name"] = "Another Loan"
	if status, resp = e.request(http.MethodPost, "/v1/loanproducts", e.token, dupShort); status != http.StatusForbidden ||
		errorCode(resp) != "error.msg.product.loan.duplicate.short.name" {
		t.Fatalf("expected duplicate short name error, status=%d body=%v", status, resp)
	}

	// Update by id.
	status, resp = e.request(http.MethodPut, "/v1/loanproducts/"+itoa(productID), e.token, map[string]any{
		"name": "Personal Loan Updated", "principal": 12000, "description": "Updated description",
	})
	if status != http.StatusOK {
		t.Fatalf("update loan product: status=%d body=%v", status, resp)
	}
	changes, _ := resp["changes"].(map[string]any)
	if changes["name"] != "Personal Loan Updated" || asInt64(changes["principal"]) != 12000 || changes["description"] != "Updated description" {
		t.Fatalf("unexpected update changes: %v", resp)
	}
	status, product = e.request(http.MethodGet, "/v1/loanproducts/"+itoa(productID), e.token, nil)
	if status != http.StatusOK || product["name"] != "Personal Loan Updated" || asInt64(product["principal"]) != 12000 {
		t.Fatalf("get updated loan product: status=%d body=%v", status, product)
	}

	// Update by external id.
	status, resp = e.request(http.MethodPut, "/v1/loanproducts/external-id/LP-001", e.token, map[string]any{
		"maxPrincipal": 60000, "interestRatePerPeriod": 2.5,
	})
	if status != http.StatusOK {
		t.Fatalf("update by external id: status=%d body=%v", status, resp)
	}
	status, product = e.request(http.MethodGet, "/v1/loanproducts/"+itoa(productID), e.token, nil)
	if status != http.StatusOK || asInt64(product["maxPrincipal"]) != 60000 || asInt64(product["annualInterestRate"]) != 30 {
		t.Fatalf("get after external id update: status=%d body=%v", status, product)
	}

	// Update cross-field and date errors.
	if status, resp = e.request(http.MethodPut, "/v1/loanproducts/"+itoa(productID), e.token, map[string]any{
		"principal": 70000,
	}); status != http.StatusBadRequest {
		t.Fatalf("expected principal over max error, status=%d body=%v", status, resp)
	}
	if status, resp = e.request(http.MethodPut, "/v1/loanproducts/"+itoa(productID), e.token, map[string]any{
		"startDate": "2026-06-01", "dateFormat": "yyyy-MM-dd", "locale": "en",
	}); status != http.StatusOK {
		t.Fatalf("set start date: status=%d body=%v", status, resp)
	}
	if status, resp = e.request(http.MethodPut, "/v1/loanproducts/"+itoa(productID), e.token, map[string]any{
		"closeDate": "2026-05-01", "dateFormat": "yyyy-MM-dd", "locale": "en",
	}); status != http.StatusForbidden ||
		errorCode(resp) != "error.msg.loan.product.close.date.cannot.be.before.start.date.close.date" {
		t.Fatalf("expected close date rule error on update, status=%d body=%v", status, resp)
	}

	// Not found cases.
	if status, resp = e.request(http.MethodGet, "/v1/loanproducts/9999", e.token, nil); status != http.StatusNotFound ||
		errorCode(resp) != "error.msg.loanproduct.id.invalid" {
		t.Fatalf("expected 404 for missing product, status=%d body=%v", status, resp)
	}
	if status, resp = e.request(http.MethodGet, "/v1/loanproducts/external-id/NOPE", e.token, nil); status != http.StatusNotFound ||
		errorCode(resp) != "error.msg.loanproduct.id.invalid" {
		t.Fatalf("expected 404 for missing external id, status=%d body=%v", status, resp)
	}
}

func createLoanProductForAccounts(t *testing.T, e *testEnv) int64 {
	t.Helper()
	status, resp := e.request(http.MethodPost, "/v1/loanproducts", e.token, validCreateBody())
	if status != http.StatusOK {
		t.Fatalf("create product: status=%d body=%v", status, resp)
	}
	return asInt64(resp["resourceId"])
}

func loanApplicationBody(productID int64) map[string]any {
	return map[string]any{
		"clientId": 1, "productId": productID, "loanType": 1,
		"externalId": "LOAN-001", "accountNo": "LN-001",
		"principal": 10000, "loanTermFrequency": 12, "loanTermFrequencyType": 2,
		"numberOfRepayments": 12, "repaymentEvery": 1, "repaymentFrequencyType": 2,
		"interestRatePerPeriod": 2, "interestRateFrequencyType": 2,
		"amortizationType": 1, "interestType": 0, "interestCalculationPeriodType": 1,
		"transactionProcessingStrategyCode": "mifos-standard-strategy",
		"expectedDisbursementDate":          "2026-01-05", "submittedOnDate": "2026-01-01",
		"dateFormat": "yyyy-MM-dd", "locale": "en",
	}
}

func TestLoanAccountLifecycle(t *testing.T) {
	e := setup(t)
	productID := createLoanProductForAccounts(t, e)

	// Permissions.
	readToken, err := security.SignAccessToken(security.AccessTokenData{
		Username: "auditor", UserID: 2, OfficeID: 1, OfficeHierarchy: ".",
		Permissions: []string{"READ_LOAN"}, Authenticated: true, ExpiresAt: time.Now().Add(time.Hour).Unix(),
	}, []byte(testSecret))
	if err != nil {
		t.Fatalf("sign read token: %v", err)
	}
	if status, _ := e.request(http.MethodGet, "/v1/loans", readToken, nil); status != http.StatusOK {
		t.Fatalf("expected 200 for READ_LOAN token, got %d", status)
	}
	if status, _ := e.request(http.MethodPost, "/v1/loans", readToken, loanApplicationBody(productID)); status != http.StatusForbidden {
		t.Fatalf("expected 403 for missing CREATE_LOAN, got %d", status)
	}

	// Validation and not found.
	bad := loanApplicationBody(productID)
	delete(bad, "principal")
	if status, resp := e.request(http.MethodPost, "/v1/loans", e.token, bad); status != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing principal, status=%d body=%v", status, resp)
	}
	bad = loanApplicationBody(productID)
	bad["principal"] = 100
	if status, resp := e.request(http.MethodPost, "/v1/loans", e.token, bad); status != http.StatusBadRequest {
		t.Fatalf("expected 400 for principal below product minimum, status=%d body=%v", status, resp)
	}
	bad = loanApplicationBody(9999)
	if status, resp := e.request(http.MethodPost, "/v1/loans", e.token, bad); status != http.StatusNotFound ||
		errorCode(resp) != "error.msg.loanproduct.id.invalid" {
		t.Fatalf("expected 404 for missing product, status=%d body=%v", status, resp)
	}

	// Create application.
	status, resp := e.request(http.MethodPost, "/v1/loans", e.token, loanApplicationBody(productID))
	if status != http.StatusOK {
		t.Fatalf("create loan: status=%d body=%v", status, resp)
	}
	loanID := asInt64(resp["loanId"])
	if loanID == 0 || asInt64(resp["resourceId"]) != loanID {
		t.Fatalf("unexpected create response: %v", resp)
	}

	// Get by id/external id and update.
	status, loan := e.request(http.MethodGet, "/v1/loans/"+itoa(loanID), e.token, nil)
	if status != http.StatusOK || loan["accountNo"] != "LN-001" || asInt64(loan["clientId"]) != 1 ||
		asInt64(loan["loanProductId"]) != productID || asInt64(loan["principal"]) != 10000 ||
		loan["status"].(map[string]any)["value"] != "Submitted and pending approval" {
		t.Fatalf("get loan: status=%d body=%v", status, loan)
	}
	if status, loan = e.request(http.MethodGet, "/v1/loans/external-id/LOAN-001", e.token, nil); status != http.StatusOK || asInt64(loan["id"]) != loanID {
		t.Fatalf("get loan by external id: status=%d body=%v", status, loan)
	}
	status, resp = e.request(http.MethodPut, "/v1/loans/"+itoa(loanID), e.token, map[string]any{"principal": 12000})
	if status != http.StatusOK || resp["changes"].(map[string]any)["principal"] == nil {
		t.Fatalf("update loan: status=%d body=%v", status, resp)
	}

	// Approve, undo approval, approve again.
	approveBody := func() map[string]any {
		return map[string]any{
			"approvedOnDate": "2026-01-02", "approvedLoanAmount": 12000,
			"expectedDisbursementDate": "2026-01-05", "dateFormat": "yyyy-MM-dd", "locale": "en",
		}
	}
	if status, resp = e.request(http.MethodPost, "/v1/loans/"+itoa(loanID)+"?command=approve", e.token, approveBody()); status != http.StatusOK {
		t.Fatalf("approve: status=%d body=%v", status, resp)
	}
	if status, loan = e.request(http.MethodGet, "/v1/loans/"+itoa(loanID), e.token, nil); status != http.StatusOK ||
		loan["status"].(map[string]any)["value"] != "Approved" || asInt64(loan["approvedPrincipal"]) != 12000 {
		t.Fatalf("after approve: status=%d body=%v", status, loan)
	}
	if status, resp = e.request(http.MethodPut, "/v1/loans/"+itoa(loanID), e.token, map[string]any{"principal": 13000}); status != http.StatusForbidden ||
		errorCode(resp) != "error.msg.loan.cannot.modify.loan.in.its.present.state" {
		t.Fatalf("expected 403 updating approved loan, status=%d body=%v", status, resp)
	}
	if status, resp = e.request(http.MethodPost, "/v1/loans/"+itoa(loanID)+"?command=undoapproval", e.token, map[string]any{}); status != http.StatusOK {
		t.Fatalf("undo approval: status=%d body=%v", status, resp)
	}
	if status, resp = e.request(http.MethodPost, "/v1/loans/"+itoa(loanID)+"?command=approve", e.token, approveBody()); status != http.StatusOK {
		t.Fatalf("re-approve: status=%d body=%v", status, resp)
	}

	// Disburse.
	if status, resp = e.request(http.MethodPost, "/v1/loans/"+itoa(loanID)+"?command=disburse", e.token, map[string]any{
		"actualDisbursementDate": "2026-01-05", "transactionAmount": 12000,
		"dateFormat": "yyyy-MM-dd", "locale": "en",
	}); status != http.StatusOK {
		t.Fatalf("disburse: status=%d body=%v", status, resp)
	}
	status, loan = e.request(http.MethodGet, "/v1/loans/"+itoa(loanID)+"?associations=repaymentSchedule,transactions", e.token, nil)
	if status != http.StatusOK || loan["status"].(map[string]any)["value"] != "Active" {
		t.Fatalf("after disburse: status=%d body=%v", status, loan)
	}
	schedule, _ := loan["repaymentSchedule"].(map[string]any)
	periods, _ := schedule["periods"].([]any)
	if len(periods) != 12 || asFloat(schedule["totalPrincipalDisbursed"]) != 12000 ||
		asFloat(schedule["totalPrincipalExpected"]) != 12000 || asFloat(schedule["totalInterestCharged"]) <= 0 {
		t.Fatalf("unexpected schedule: %v", schedule)
	}
	firstPeriod := periods[0].(map[string]any)
	if firstPeriod["dueDate"] != "2026-02-05" || firstPeriod["fromDate"] != "2026-01-05" ||
		asFloat(firstPeriod["interestDue"]) != 240 || firstPeriod["complete"].(bool) {
		t.Fatalf("unexpected first period: %v", firstPeriod)
	}
	totalExpected := asFloat(schedule["totalRepaymentExpected"])
	txns, _ := loan["transactions"].([]any)
	if len(txns) != 1 {
		t.Fatalf("expected one disbursement transaction, got %v", txns)
	}
	if txns[0].(map[string]any)["type"].(map[string]any)["value"] != "Disbursement" {
		t.Fatalf("unexpected disbursement transaction: %v", txns[0])
	}

	// Partial repayment allocates interest then principal.
	status, resp = e.request(http.MethodPost, "/v1/loans/"+itoa(loanID)+"/transactions?command=repayment", e.token, map[string]any{
		"transactionDate": "2026-01-10", "transactionAmount": 1000, "paymentTypeId": 1,
		"dateFormat": "yyyy-MM-dd", "locale": "en",
	})
	if status != http.StatusOK {
		t.Fatalf("repayment: status=%d body=%v", status, resp)
	}
	txID := asInt64(resp["resourceId"])
	status, tx := e.request(http.MethodGet, "/v1/loans/"+itoa(loanID)+"/transactions/"+itoa(txID), e.token, nil)
	if status != http.StatusOK || asFloat(tx["interestPortion"]) != 240 || asFloat(tx["principalPortion"]) != 760 ||
		asFloat(tx["overpaymentPortion"]) != 0 || tx["type"].(map[string]any)["value"] != "Repayment" {
		t.Fatalf("unexpected repayment transaction: status=%d body=%v", status, tx)
	}

	// Undo disbursal is blocked after a repayment.
	if status, resp = e.request(http.MethodPost, "/v1/loans/"+itoa(loanID)+"?command=undodisbursal", e.token, map[string]any{}); status != http.StatusForbidden ||
		errorCode(resp) != "error.msg.loan.disbursal.cannot.be.undone" {
		t.Fatalf("expected 403 undo disbursal, status=%d body=%v", status, resp)
	}

	// Final repayment closes the loan.
	remaining := totalExpected - 1000
	status, resp = e.request(http.MethodPost, "/v1/loans/external-id/LOAN-001/transactions?command=repayment", e.token, map[string]any{
		"transactionDate": "2026-01-20", "transactionAmount": remaining,
		"dateFormat": "yyyy-MM-dd", "locale": "en",
	})
	if status != http.StatusOK {
		t.Fatalf("final repayment: status=%d body=%v", status, resp)
	}
	status, loan = e.request(http.MethodGet, "/v1/loans/"+itoa(loanID), e.token, nil)
	if status != http.StatusOK || loan["status"].(map[string]any)["value"] != "Closed (obligations met)" ||
		asFloat(loan["summary"].(map[string]any)["totalOutstanding"]) != 0 {
		t.Fatalf("after final repayment: status=%d body=%v", status, loan)
	}
	status, rawTransactions := e.requestRaw(http.MethodGet, "/v1/loans/"+itoa(loanID)+"/transactions", e.token, nil)
	var txList []map[string]any
	if err := json.Unmarshal(rawTransactions, &txList); status != http.StatusOK || err != nil || len(txList) != 3 {
		t.Fatalf("list transactions: status=%d err=%v body=%s", status, err, string(rawTransactions))
	}
	status, rawTransactions = e.requestRaw(http.MethodGet, "/v1/loans/external-id/LOAN-001/transactions", e.token, nil)
	if err := json.Unmarshal(rawTransactions, &txList); status != http.StatusOK || err != nil || len(txList) != 3 {
		t.Fatalf("list transactions by external id: status=%d err=%v body=%s", status, err, string(rawTransactions))
	}
	status, rawTransactions = e.requestRaw(http.MethodGet, "/v1/loans", e.token, nil)
	var loans []map[string]any
	if err := json.Unmarshal(rawTransactions, &loans); status != http.StatusOK || err != nil || len(loans) != 1 {
		t.Fatalf("list loans: status=%d err=%v body=%s", status, err, string(rawTransactions))
	}

	// Reject, withdraw and delete flows.
	body := loanApplicationBody(productID)
	body["accountNo"] = "LN-002"
	body["externalId"] = "LOAN-002"
	status, resp = e.request(http.MethodPost, "/v1/loans", e.token, body)
	if status != http.StatusOK {
		t.Fatalf("create second loan: status=%d body=%v", status, resp)
	}
	secondID := asInt64(resp["loanId"])
	if status, resp = e.request(http.MethodPost, "/v1/loans/"+itoa(secondID)+"?command=reject", e.token, map[string]any{
		"rejectedOnDate": "2026-01-03", "dateFormat": "yyyy-MM-dd", "locale": "en",
	}); status != http.StatusOK {
		t.Fatalf("reject: status=%d body=%v", status, resp)
	}
	body["accountNo"] = "LN-003"
	body["externalId"] = "LOAN-003"
	status, resp = e.request(http.MethodPost, "/v1/loans", e.token, body)
	if status != http.StatusOK {
		t.Fatalf("create third loan: status=%d body=%v", status, resp)
	}
	thirdID := asInt64(resp["loanId"])
	if status, resp = e.request(http.MethodPost, "/v1/loans/"+itoa(thirdID)+"?command=withdrawnByApplicant", e.token, map[string]any{
		"withdrawnOnDate": "2026-01-03", "dateFormat": "yyyy-MM-dd", "locale": "en",
	}); status != http.StatusOK {
		t.Fatalf("withdraw: status=%d body=%v", status, resp)
	}
	body["accountNo"] = "LN-004"
	body["externalId"] = "LOAN-004"
	status, resp = e.request(http.MethodPost, "/v1/loans", e.token, body)
	if status != http.StatusOK {
		t.Fatalf("create fourth loan: status=%d body=%v", status, resp)
	}
	fourthID := asInt64(resp["loanId"])
	if status, resp = e.request(http.MethodDelete, "/v1/loans/"+itoa(fourthID), e.token, nil); status != http.StatusOK {
		t.Fatalf("delete: status=%d body=%v", status, resp)
	}
	if status, resp = e.request(http.MethodGet, "/v1/loans/"+itoa(fourthID), e.token, nil); status != http.StatusNotFound ||
		errorCode(resp) != "error.msg.loan.id.invalid" {
		t.Fatalf("expected 404 after delete, status=%d body=%v", status, resp)
	}

	// Template and unsupported product accounting rule.
	if status, template := e.request(http.MethodGet, "/v1/loans/template", e.token, nil); status != http.StatusOK ||
		len(template["productOptions"].([]any)) != 1 || len(template["repaymentFrequencyTypeOptions"].([]any)) != 5 {
		t.Fatalf("loan template: status=%d body=%v", status, template)
	}
	if _, err := e.store.Pool.Exec(context.Background(), `UPDATE m_product_loan SET accounting_type = 2 WHERE id = $1`, productID); err != nil {
		t.Fatalf("set accounting type: %v", err)
	}
	body["accountNo"] = "LN-005"
	body["externalId"] = "LOAN-005"
	if status, resp = e.request(http.MethodPost, "/v1/loans", e.token, body); status != http.StatusNotImplemented {
		t.Fatalf("expected 501 for accounting-enabled product, status=%d body=%v", status, resp)
	}
}
