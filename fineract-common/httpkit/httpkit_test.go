package httpkit_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/httpkit"
)

func TestMiddlewareAndHelpers(t *testing.T) {
	handler := httpkit.RecoverMiddleware(httpkit.ContextMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/panic" {
			panic("boom")
		}
		if r.URL.Path == "/err" {
			httpkit.WriteError(w, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.client.id.invalid",
				DefaultUserMessage:       "Client not found",
			})
			return
		}
		httpkit.WriteJSON(w, http.StatusOK, map[string]string{
			"tenant": core.TenantIDFromContext(r.Context()),
			"reqId":  core.RequestIDFromContext(r.Context()),
			"idem":   core.IdempotencyKeyFromContext(r.Context()),
		})
	})))

	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	req.Header.Set(httpkit.HeaderTenantID, "bank1")
	req.Header.Set(httpkit.HeaderIdempotencyKey, "abc-123")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["tenant"] != "bank1" || body["idem"] != "abc-123" || body["reqId"] == "" {
		t.Fatalf("unexpected context echo: %+v", body)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/err", nil))
	if rec.Code != 404 {
		t.Fatalf("want 404, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if rec.Code != 500 {
		t.Fatalf("want 500, got %d", rec.Code)
	}

	var dst struct{ Name string }
	badReq := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString("{bad"))
	if err := httpkit.DecodeJSONStrict(badReq, 1024, &dst); err == nil {
		t.Fatal("expected InvalidJsonException")
	}
	if _, err := httpkit.ParseInt64Param("0", "clientId"); err == nil {
		t.Fatal("expected validation error for 0")
	}
}
