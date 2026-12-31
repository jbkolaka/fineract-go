package batchcobsvc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPBatchDispatcherAndSSRFGuard(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/clients" && r.Method == http.MethodPost {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"resourceId":77}`))
			return
		}
		if r.URL.Path == "/v1/clients/77" && r.Method == http.MethodGet {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":77,"displayName":"Alice"}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	d := NewHTTPBatchDispatcher(map[string]string{"clients": srv.URL}, srv.Client())

	// Reject SSRF attempt
	bad := d.Dispatch(context.Background(), BatchRequest{RequestID: 1, RelativeURL: "http://169.254.169.254/latest/meta-data", Method: "GET"})
	if bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected SSRF rejected with 400, got %d", bad.StatusCode)
	}
	// Reject path traversal
	bad = d.Dispatch(context.Background(), BatchRequest{RequestID: 2, RelativeURL: "clients/../secret", Method: "GET"})
	if bad.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected traversal rejected with 400, got %d", bad.StatusCode)
	}
	// Allowlisted chained request
	r1 := d.Dispatch(context.Background(), BatchRequest{RequestID: 1, RelativeURL: "clients", Method: "POST", Body: `{"firstname":"Alice"}`})
	if r1.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", r1.StatusCode)
	}
	resolved := SubstituteJSONPath("clients/$.resourceId", r1.Body)
	r2 := d.Dispatch(context.Background(), BatchRequest{RequestID: 2, RelativeURL: resolved, Method: "GET"})
	if r2.StatusCode != http.StatusOK || resolved != "clients/77" {
		t.Fatalf("unexpected chained result: path=%s status=%d", resolved, r2.StatusCode)
	}
}
