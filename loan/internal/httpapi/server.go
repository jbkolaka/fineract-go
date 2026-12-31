package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/httpkit"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/loan/internal/config"
	delsvc "github.com/jbkolaka/fineract-go/loan/internal/portfolio/delinquency/service"
	loanaccountservice "github.com/jbkolaka/fineract-go/loan/pkg/portfolio/loanaccount/service"
	"github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanproduct/service"
	"github.com/jbkolaka/fineract-go/loan/internal/store/postgres"
)

const maxRequestBody = 1 << 20
const permissionResource = "LOANPRODUCT"
const loanPermissionResource = "LOAN"

// Server translates LoanProductsApiResource and LoansApiResource to net/http.
type Server struct {
	cfg                config.Config
	store              *postgres.Store
	loanProductService *service.LoanProductService
	loanAccountService *loanaccountservice.LoanAccountService
	delinquencyService *delsvc.DelinquencyService
	security           *security.PlatformSecurityContext
}

func New(cfg config.Config, store *postgres.Store) *Server {
	return &Server{
		cfg:                cfg,
		store:              store,
		loanProductService: service.NewLoanProductService(store),
		loanAccountService: loanaccountservice.NewLoanAccountService(store),
		delinquencyService: delsvc.NewDelinquencyService(store),
		security:           security.NewPlatformSecurityContext([]byte(cfg.TokenSecret)),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /readyz", s.readyz)

	// LoanProductsApiResource
	mux.HandleFunc("GET /v1/loanproducts", s.withAuth(s.retrieveLoanProducts))
	mux.HandleFunc("GET /v1/loanproducts/template", s.withAuth(s.retrieveLoanProductTemplate))
	mux.HandleFunc("POST /v1/loanproducts", s.withAuth(s.createLoanProduct))
	mux.HandleFunc("GET /v1/loanproducts/{productId}", s.withAuth(s.retrieveLoanProduct))
	mux.HandleFunc("PUT /v1/loanproducts/{productId}", s.withAuth(s.updateLoanProduct))
	mux.HandleFunc("GET /v1/loanproducts/external-id/{externalProductId}", s.withAuth(s.retrieveLoanProductByExternalID))
	mux.HandleFunc("PUT /v1/loanproducts/external-id/{externalProductId}", s.withAuth(s.updateLoanProductByExternalID))

	// Delinquency ranges & buckets
	mux.HandleFunc("GET /v1/delinquency/ranges", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.delinquencyService.ListRanges(r.Context(), u)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}))
	mux.HandleFunc("POST /v1/delinquency/ranges", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readJsonCommand(r)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		res, err := s.delinquencyService.CreateRange(r.Context(), u, cmd)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}))
	mux.HandleFunc("GET /v1/delinquency/buckets", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.delinquencyService.ListBuckets(r.Context(), u)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}))
	mux.HandleFunc("POST /v1/delinquency/buckets", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readJsonCommand(r)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		res, err := s.delinquencyService.CreateBucket(r.Context(), u, cmd)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}))

	// LoansApiResource. A single wildcard dispatcher avoids Go mux conflicts between
	// /v1/loans/external-id/{id} and /v1/loans/{id}/transactions.
	mux.HandleFunc("/v1/loans", s.withAuth(s.loanRoot))
	mux.HandleFunc("/v1/loans/{path...}", s.withAuth(s.loanSubpath))

	return httpkit.RecoverMiddleware(httpkit.ContextMiddleware(mux))
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

// apiError wraps a prepared global error response so writeError can keep its HTTP status.
type apiError struct {
	status int
	resp   core.ApiGlobalErrorResponse
}

func (e *apiError) Error() string                                    { return e.resp.Error() }
func (e *apiError) Status() int                                      { return e.status }
func (e *apiError) GlobalErrorResponse() core.ApiGlobalErrorResponse { return e.resp }

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if body == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(body)
}

func (s *Server) writeError(w http.ResponseWriter, r *http.Request, err error) {
	if err == nil {
		err = errors.New("unknown error")
	}
	if he, ok := errorsAsHTTPError(err); ok {
		status := he.Status()
		resp := he.GlobalErrorResponse()
		if status == 0 {
			status = resp.Status()
		}
		if status == 0 {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	slog.Error("unhandled request error", "method", r.Method, "path", r.URL.Path, "error", err)
	writeJSON(w, http.StatusInternalServerError, core.NewGlobalErrorResponse(http.StatusInternalServerError,
		"error.msg.internal.server.error", "Internal server error", "Internal server error", nil))
}

func readJsonCommand(r *http.Request) (*core.JsonCommand, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBody+1))
	if err != nil {
		return nil, &core.InvalidJsonException{}
	}
	if len(body) > maxRequestBody {
		return nil, &core.InvalidJsonException{}
	}
	return core.NewJsonCommand(string(body))
}

func pathInt64(r *http.Request, name string) (int64, error) {
	raw := r.PathValue(name)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterErrorWithValue("validation.msg.invalid.number", "The parameter `"+name+"` is not a valid number.", name, raw),
		}}
	}
	return id, nil
}

func queryBool(r *http.Request, name string) (bool, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return false, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterErrorWithValue("validation.msg.invalid.boolean", "The parameter `"+name+"` is not a valid boolean.", name, raw),
		}}
	}
	return v, nil
}

func (s *Server) retrieveLoanProducts(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission(permissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanProductService.RetrieveAllLoanProducts(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveLoanProductTemplate(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission(permissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	isProductMix, err := queryBool(r, "isProductMixTemplate")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if isProductMix {
		s.writeError(w, r, &apiError{status: http.StatusNotImplemented, resp: core.NewGlobalErrorResponse(http.StatusNotImplemented, "validation.msg.not.implemented",
			"Product mix template is not implemented by the loan service",
			"Product mix template is not implemented by the loan service", nil)})
		return
	}
	result, err := s.loanProductService.RetrieveTemplate(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) createLoanProduct(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasCreatePermission(permissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanProductService.CreateLoanProduct(r.Context(), cmd, user.Data.UserID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveLoanProduct(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission(permissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "productId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	template, err := queryBool(r, "template")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if template {
		result, err := s.loanProductService.RetrieveLoanProductWithTemplate(r.Context(), id)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, result)
		return
	}
	result, err := s.loanProductService.RetrieveLoanProductByID(r.Context(), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) updateLoanProduct(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasUpdatePermission(permissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "productId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanProductService.UpdateLoanProduct(r.Context(), id, cmd, user.Data.UserID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveLoanProductByExternalID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission(permissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	externalID := r.PathValue("externalProductId")
	template, err := queryBool(r, "template")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if template {
		product, err := s.loanProductService.RetrieveLoanProductByExternalID(r.Context(), externalID)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		full, err := s.loanProductService.RetrieveLoanProductWithTemplate(r.Context(), product.ID)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, full)
		return
	}
	result, err := s.loanProductService.RetrieveLoanProductByExternalID(r.Context(), externalID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) updateLoanProductByExternalID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasUpdatePermission(permissionResource); err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.loanProductService.UpdateLoanProductByExternalID(r.Context(), r.PathValue("externalProductId"), cmd, user.Data.UserID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
