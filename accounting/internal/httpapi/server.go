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

	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/closure/data"
	closureservice "github.com/jbkolaka/fineract-go/accounting/internal/accounting/closure/service"
	financialservice "github.com/jbkolaka/fineract-go/accounting/internal/accounting/financialactivityaccount/service"
	glaccountservice "github.com/jbkolaka/fineract-go/accounting/internal/accounting/glaccount/service"
	journaldata "github.com/jbkolaka/fineract-go/accounting/pkg/accounting/journalentry/data"
	journalservice "github.com/jbkolaka/fineract-go/accounting/internal/accounting/journalentry/service"
	pmservice "github.com/jbkolaka/fineract-go/accounting/internal/accounting/producttoaccountmapping/service"
	provservice "github.com/jbkolaka/fineract-go/accounting/internal/accounting/provisioning/service"
	ruleservice "github.com/jbkolaka/fineract-go/accounting/internal/accounting/rule/service"
	"github.com/jbkolaka/fineract-go/accounting/internal/config"
	"github.com/jbkolaka/fineract-go/accounting/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/httpkit"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

const maxRequestBody = 1 << 20

// Server translates the Fineract accounting API resources to net/http.
type Server struct {
	cfg              config.Config
	store            *postgres.Store
	glAccountService *glaccountservice.GLAccountService
	closureService   *closureservice.GLClosureService
	journalService   *journalservice.JournalEntryService
	financialService *financialservice.FinancialActivityAccountService
	ruleService      *ruleservice.AccountingRuleService
	mappingService   *pmservice.ProductMappingService
	provService      *provservice.ProvisioningService
	security         *security.PlatformSecurityContext
}

func New(cfg config.Config, store *postgres.Store) *Server {
	glAccountService := glaccountservice.NewGLAccountService(store)
	return &Server{
		cfg:              cfg,
		store:            store,
		glAccountService: glAccountService,
		closureService:   closureservice.NewGLClosureService(store),
		journalService:   journalservice.NewJournalEntryService(store, glAccountService),
		financialService: financialservice.NewFinancialActivityAccountService(store, glAccountService),
		ruleService:      ruleservice.NewAccountingRuleService(store, glAccountService),
		mappingService:   pmservice.NewProductMappingService(store),
		provService:      provservice.NewProvisioningService(store),
		security:         security.NewPlatformSecurityContext([]byte(cfg.TokenSecret)),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /readyz", s.readyz)

	// GLAccountsApiResource
	mux.HandleFunc("GET /v1/glaccounts", s.withAuth(s.retrieveGLAccounts))
	mux.HandleFunc("GET /v1/glaccounts/template", s.withAuth(s.retrieveGLAccountTemplate))
	mux.HandleFunc("POST /v1/glaccounts", s.withAuth(s.createGLAccount))
	mux.HandleFunc("GET /v1/glaccounts/{glAccountId}", s.withAuth(s.retrieveGLAccount))
	mux.HandleFunc("PUT /v1/glaccounts/{glAccountId}", s.withAuth(s.updateGLAccount))
	mux.HandleFunc("DELETE /v1/glaccounts/{glAccountId}", s.withAuth(s.deleteGLAccount))

	// GLClosuresApiResource
	mux.HandleFunc("GET /v1/glclosures", s.withAuth(s.retrieveGLClosures))
	mux.HandleFunc("POST /v1/glclosures", s.withAuth(s.createGLClosure))
	mux.HandleFunc("GET /v1/glclosures/{glClosureId}", s.withAuth(s.retrieveGLClosure))
	mux.HandleFunc("PUT /v1/glclosures/{glClosureId}", s.withAuth(s.updateGLClosure))
	mux.HandleFunc("DELETE /v1/glclosures/{glClosureId}", s.withAuth(s.deleteGLClosure))

	// FinancialActivityAccountsApiResource
	mux.HandleFunc("GET /v1/financialactivityaccounts", s.withAuth(s.retrieveFinancialActivityAccounts))
	mux.HandleFunc("GET /v1/financialactivityaccounts/template", s.withAuth(s.retrieveFinancialActivityAccountTemplate))
	mux.HandleFunc("POST /v1/financialactivityaccounts", s.withAuth(s.createFinancialActivityAccount))
	mux.HandleFunc("GET /v1/financialactivityaccounts/{mappingId}", s.withAuth(s.retrieveFinancialActivityAccount))
	mux.HandleFunc("PUT /v1/financialactivityaccounts/{mappingId}", s.withAuth(s.updateFinancialActivityAccount))
	mux.HandleFunc("DELETE /v1/financialactivityaccounts/{mappingId}", s.withAuth(s.deleteFinancialActivityAccount))

	// AccountingRuleApiResource
	mux.HandleFunc("GET /v1/accountingrules", s.withAuth(s.retrieveAccountingRules))
	mux.HandleFunc("GET /v1/accountingrules/template", s.withAuth(s.retrieveAccountingRuleTemplate))
	mux.HandleFunc("POST /v1/accountingrules", s.withAuth(s.createAccountingRule))
	mux.HandleFunc("GET /v1/accountingrules/{accountingRuleId}", s.withAuth(s.retrieveAccountingRule))
	mux.HandleFunc("PUT /v1/accountingrules/{accountingRuleId}", s.withAuth(s.updateAccountingRule))
	mux.HandleFunc("DELETE /v1/accountingrules/{accountingRuleId}", s.withAuth(s.deleteAccountingRule))

	// JournalEntriesApiResource
	mux.HandleFunc("GET /v1/journalentries", s.withAuth(s.retrieveJournalEntries))
	mux.HandleFunc("GET /v1/journalentries/trialbalance", s.withAuth(s.retrieveTrialBalance))
	mux.HandleFunc("POST /v1/journalentries", s.withAuth(s.createJournalEntry))
	mux.HandleFunc("GET /v1/journalentries/{journalEntryId}", s.withAuth(s.retrieveJournalEntry))
	mux.HandleFunc("POST /v1/journalentries/{transactionId}", s.withAuth(s.reverseJournalEntry))

	// ProductToAccountMappings
	mux.HandleFunc("GET /v1/producttoaccountmappings", s.withAuth(s.listProductMappings))
	mux.HandleFunc("POST /v1/producttoaccountmappings", s.withAuth(s.createProductMapping))
	mux.HandleFunc("DELETE /v1/producttoaccountmappings/{mappingId}", s.withAuth(s.deleteProductMapping))

	// ProvisioningEntriesApiResource
	mux.HandleFunc("GET /v1/provisioningentries", s.withAuth(s.listProvisioningEntries))
	mux.HandleFunc("POST /v1/provisioningentries", s.withAuth(s.createProvisioningEntry))
	mux.HandleFunc("GET /v1/provisioningentries/{entryId}", s.withAuth(s.getProvisioningEntry))

	return httpkit.RecoverMiddleware(httpkit.ContextMiddleware(mux))
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Pool.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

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

func decodeJSON(r *http.Request, out any) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBody+1))
	if err != nil || len(body) > maxRequestBody {
		return &core.InvalidJsonException{}
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return &core.InvalidJsonException{}
	}
	if err := json.Unmarshal(body, out); err != nil {
		return &core.InvalidJsonException{}
	}
	return nil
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

func queryInt64(r *http.Request, name string) (*int64, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterErrorWithValue("validation.msg.invalid.number", "The parameter `"+name+"` is not a valid number.", name, raw),
		}}
	}
	return &v, nil
}

func queryInt(r *http.Request, name string) (*int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterErrorWithValue("validation.msg.invalid.number", "The parameter `"+name+"` is not a valid number.", name, raw),
		}}
	}
	return &v, nil
}

func queryBoolPtr(r *http.Request, name string) (*bool, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterErrorWithValue("validation.msg.invalid.boolean", "The parameter `"+name+"` is not a valid boolean.", name, raw),
		}}
	}
	return &v, nil
}

func queryBool(r *http.Request, name string) (bool, error) {
	v, err := queryBoolPtr(r, name)
	if v == nil || err != nil {
		return false, err
	}
	return *v, nil
}

func queryDate(r *http.Request, name string) (*time.Time, error) {
	q := r.URL.Query()
	raw := strings.TrimSpace(q.Get(name))
	if raw == "" {
		return nil, nil
	}
	return core.ParseFineractDate(raw, name, q.Get("dateFormat"), q.Get("locale"))
}

// ---- GL accounts ----

func (s *Server) retrieveGLAccounts(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("GLACCOUNT"); err != nil {
		s.writeError(w, r, err)
		return
	}
	accountType, err := queryInt(r, "type")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	usage, err := queryInt(r, "usage")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	manualEntriesAllowed, err := queryBoolPtr(r, "manualEntriesAllowed")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	disabled, err := queryBoolPtr(r, "disabled")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	runningBalance, err := queryBool(r, "fetchRunningBalance")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.glAccountService.RetrieveAllGLAccounts(r.Context(), accountType, r.URL.Query().Get("searchParam"),
		usage, manualEntriesAllowed, disabled, runningBalance)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveGLAccountTemplate(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("GLACCOUNT"); err != nil {
		s.writeError(w, r, err)
		return
	}
	accountType, err := queryInt(r, "type")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.glAccountService.RetrieveNewGLAccountDetails(r.Context(), accountType)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveGLAccount(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("GLACCOUNT"); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "glAccountId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	runningBalance, err := queryBool(r, "fetchRunningBalance")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	template, err := queryBool(r, "template")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.glAccountService.RetrieveGLAccountById(r.Context(), id, runningBalance)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if template {
		result, err = s.glAccountService.AddTemplateDetails(r.Context(), result)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) createGLAccount(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasCreatePermission("GLACCOUNT"); err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.glAccountService.CreateGLAccount(r.Context(), cmd, user.Data.UserID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) updateGLAccount(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasUpdatePermission("GLACCOUNT"); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "glAccountId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.glAccountService.UpdateGLAccount(r.Context(), id, cmd, user.Data.UserID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) deleteGLAccount(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasDeletePermission("GLACCOUNT"); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "glAccountId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.glAccountService.DeleteGLAccount(r.Context(), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// ---- GL closures ----

func (s *Server) retrieveGLClosures(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("GLCLOSURE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	officeID, err := queryInt64(r, "officeId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.closureService.RetrieveAllGLClosures(r.Context(), officeID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveGLClosure(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("GLCLOSURE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "glClosureId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	template, err := queryBool(r, "template")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.closureService.RetrieveGLClosureById(r.Context(), id, template)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) createGLClosure(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasCreatePermission("GLCLOSURE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	var req data.GLClosureCreateRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.closureService.CreateGLClosure(r.Context(), req, user.Data.UserID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) updateGLClosure(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasUpdatePermission("GLCLOSURE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "glClosureId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var req data.GLClosureUpdateRequest
	if err := decodeJSON(r, &req); err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.closureService.UpdateGLClosure(r.Context(), id, req, user.Data.UserID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) deleteGLClosure(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasDeletePermission("GLCLOSURE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "glClosureId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.closureService.DeleteGLClosure(r.Context(), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// ---- Financial activity accounts ----

func (s *Server) retrieveFinancialActivityAccounts(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("FINANCIALACTIVITYACCOUNT"); err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.financialService.RetrieveAll(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveFinancialActivityAccountTemplate(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("FINANCIALACTIVITYACCOUNT"); err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.financialService.GetFinancialActivityAccountTemplate(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveFinancialActivityAccount(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("FINANCIALACTIVITYACCOUNT"); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "mappingId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	template, err := queryBool(r, "template")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.financialService.Retrieve(r.Context(), id, template)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) createFinancialActivityAccount(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasCreatePermission("FINANCIALACTIVITYACCOUNT"); err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.financialService.Create(r.Context(), cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) updateFinancialActivityAccount(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasUpdatePermission("FINANCIALACTIVITYACCOUNT"); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "mappingId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.financialService.Update(r.Context(), id, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) deleteFinancialActivityAccount(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasDeletePermission("FINANCIALACTIVITYACCOUNT"); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "mappingId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.financialService.Delete(r.Context(), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// ---- Accounting rules ----

func (s *Server) retrieveAccountingRules(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("ACCOUNTINGRULE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	includeAccounts := false
	for _, v := range r.URL.Query()["associations"] {
		for _, part := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(part), "all") {
				includeAccounts = true
			}
		}
	}
	hierarchyPattern := user.Data.OfficeHierarchy + "%"
	result, err := s.ruleService.RetrieveAllAccountingRules(r.Context(), hierarchyPattern, includeAccounts)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveAccountingRuleTemplate(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("ACCOUNTINGRULE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.ruleService.RetrieveTemplate(r.Context(), nil)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveAccountingRule(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("ACCOUNTINGRULE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "accountingRuleId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.ruleService.RetrieveAccountingRuleById(r.Context(), id)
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
		result, err = s.ruleService.RetrieveTemplate(r.Context(), result)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) createAccountingRule(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasCreatePermission("ACCOUNTINGRULE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.ruleService.CreateAccountingRule(r.Context(), cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) updateAccountingRule(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasUpdatePermission("ACCOUNTINGRULE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "accountingRuleId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.ruleService.UpdateAccountingRule(r.Context(), id, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) deleteAccountingRule(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasDeletePermission("ACCOUNTINGRULE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "accountingRuleId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.ruleService.DeleteAccountingRule(r.Context(), id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// ---- Journal entries ----

func (s *Server) retrieveJournalEntries(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("JOURNALENTRY"); err != nil {
		s.writeError(w, r, err)
		return
	}
	officeID, err := queryInt64(r, "officeId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	glAccountID, err := queryInt64(r, "glAccountId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	manualEntriesOnly, err := queryBoolPtr(r, "manualEntriesOnly")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	entityType, err := queryInt(r, "entityType")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	offset, err := queryInt(r, "offset")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	limit, err := queryInt(r, "limit")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	fromDate, err := queryDate(r, "fromDate")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	toDate, err := queryDate(r, "toDate")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	submittedFrom, err := queryDate(r, "submittedOnDateFrom")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	submittedTo, err := queryDate(r, "submittedOnDateTo")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var entrySource *journaldata.JournalEntrySource
	if raw := strings.TrimSpace(r.URL.Query().Get("entrySource")); raw != "" {
		var source journaldata.JournalEntrySource
		switch strings.ToUpper(raw) {
		case string(journaldata.JournalEntrySourceManual):
			source = journaldata.JournalEntrySourceManual
		case string(journaldata.JournalEntrySourceSystem):
			source = journaldata.JournalEntrySourceSystem
		default:
			s.writeError(w, r, &core.UnrecognizedQueryParamException{
				Key: "entrySource", Value: raw, SupportedValues: []any{"MANUAL", "SYSTEM"},
			})
			return
		}
		entrySource = &source
	}
	runningBalance, err := queryBool(r, "runningBalance")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	transactionDetails, err := queryBool(r, "transactionDetails")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	params := journalservice.ListJournalEntriesParams{
		OfficeID:           officeID,
		GlAccountID:        glAccountID,
		ManualEntriesOnly:  manualEntriesOnly,
		EntrySource:        entrySource,
		FromDate:           fromDate,
		ToDate:             toDate,
		SubmittedFromDate:  submittedFrom,
		SubmittedToDate:    submittedTo,
		TransactionID:      r.URL.Query().Get("transactionId"),
		EntityType:         entityType,
		RunningBalance:     runningBalance,
		TransactionDetails: transactionDetails,
		OfficeHierarchy:    user.Data.OfficeHierarchy,
	}
	if offset != nil {
		params.Offset = *offset
	}
	if limit != nil {
		params.Limit = *limit
	}
	result, err := s.journalService.RetrieveAllJournalEntries(r.Context(), params)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveJournalEntry(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("JOURNALENTRY"); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "journalEntryId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	runningBalance, err := queryBool(r, "runningBalance")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	transactionDetails, err := queryBool(r, "transactionDetails")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.journalService.RetrieveGLJournalEntryById(r.Context(), id, user.Data.OfficeHierarchy, runningBalance, transactionDetails)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) createJournalEntry(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasCreatePermission("JOURNALENTRY"); err != nil {
		s.writeError(w, r, err)
		return
	}
	switch strings.TrimSpace(r.URL.Query().Get("command")) {
	case "updateRunningBalance":
		s.writeError(w, r, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.feature.not.implemented",
			DefaultUserMessage:       "updateRunningBalance is not implemented by the accounting service",
		})
		return
	case "defineOpeningBalance":
		s.writeError(w, r, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.feature.not.implemented",
			DefaultUserMessage:       "defineOpeningBalance is not implemented by the accounting service",
		})
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.journalService.CreateJournalEntry(r.Context(), cmd, user.Data.UserID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) reverseJournalEntry(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasPermissionTo("REVERSE_JOURNALENTRY"); err != nil {
		s.writeError(w, r, err)
		return
	}
	commandParam := strings.TrimSpace(r.URL.Query().Get("command"))
	if commandParam != "reverse" {
		s.writeError(w, r, &core.UnrecognizedQueryParamException{
			Key: "command", Value: commandParam, SupportedValues: []any{"reverse"},
		})
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.journalService.RevertJournalEntry(r.Context(), r.PathValue("transactionId"), cmd, user.Data.UserID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
