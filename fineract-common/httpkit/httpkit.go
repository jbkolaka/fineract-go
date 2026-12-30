package httpkit

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

const (
	HeaderTenantID       = "Fineract-Platform-TenantId"
	HeaderRequestID      = "X-Request-Id"
	HeaderCorrelationID  = "X-Correlation-Id"
	HeaderIdempotencyKey = "Idempotency-Key"
)

// WriteJSON encodes payload as JSON with the given HTTP status.
func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// WriteError writes a Fineract ApiGlobalErrorResponse for err.
func WriteError(w http.ResponseWriter, err error) {
	if he, ok := core.ToHTTPError(err); ok {
		WriteJSON(w, he.Status(), he.GlobalErrorResponse())
		return
	}
	resp := core.NewGlobalErrorResponse(
		http.StatusInternalServerError,
		"error.msg.internal.server.error",
		"Unexpected internal server error.",
		"An unexpected error occurred.",
		nil,
	)
	WriteJSON(w, http.StatusInternalServerError, resp)
}

// DecodeJSONStrict reads a bounded JSON body and returns InvalidJsonException on failure.
func DecodeJSONStrict(r *http.Request, maxBytes int64, dst any) error {
	if maxBytes <= 0 {
		maxBytes = 1 << 20 // 1 MiB
	}
	limited := io.LimitReader(r.Body, maxBytes+1)
	b, err := io.ReadAll(limited)
	if err != nil || int64(len(b)) > maxBytes || len(strings.TrimSpace(string(b))) == 0 {
		return &core.InvalidJsonException{}
	}
	if err := json.Unmarshal(b, dst); err != nil {
		return &core.InvalidJsonException{}
	}
	return nil
}

// ParseInt64Param parses a path/query ID parameter cleanly.
func ParseInt64Param(raw, paramName string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id <= 0 {
		return 0, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.invalid.integer", "The parameter "+paramName+" must be a positive integer.", paramName, raw),
			},
		}
	}
	return id, nil
}

// ContextMiddleware attaches Fineract tenant ID, request ID, correlation ID, and idempotency key to context.
func ContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		tenant := strings.TrimSpace(r.Header.Get(HeaderTenantID))
		if tenant == "" {
			tenant = "default"
		}
		ctx = core.WithTenantID(ctx, tenant)

		reqID := strings.TrimSpace(r.Header.Get(HeaderRequestID))
		if reqID == "" {
			var buf [12]byte
			_, _ = rand.Read(buf[:])
			reqID = hex.EncodeToString(buf[:])
		}
		ctx = core.WithRequestID(ctx, reqID)
		w.Header().Set(HeaderRequestID, reqID)

		if corrID := strings.TrimSpace(r.Header.Get(HeaderCorrelationID)); corrID != "" {
			ctx = core.WithCorrelationID(ctx, corrID)
		}
		if idem := strings.TrimSpace(r.Header.Get(HeaderIdempotencyKey)); idem != "" {
			ctx = core.WithIdempotencyKey(ctx, idem)
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RecoverMiddleware converts panics into structured Fineract 500 JSON responses.
func RecoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				WriteError(w, nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
