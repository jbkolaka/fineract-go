package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

// --- Domain & Service Interfaces (Decoupled dependencies) ---

type SecurityContext interface {
	ValidateHasReadPermission(ctx context.Context, resourceName string) error
}

type AccountTransfersReadService interface {
	RetrieveTemplate(ctx context.Context, params AccountTransSearchParam) (AccountTransferData, error)
	RetrieveAll(ctx context.Context, search SearchParameters, accountDetailID *int64) (Page[AccountTransferData], error)
	RetrieveOne(ctx context.Context, transferID int64) (AccountTransferData, error)
	RetrieveRefundByTransferTemplate(ctx context.Context, params AccountTransSearchParam) (AccountTransferData, error)
}

type CommandWriteService interface {
	CreateAccountTransfer(ctx context.Context, req AccountTransferRequest) (CommandProcessingResult, error)
	RefundByTransfer(ctx context.Context, req AccountTransferRequest) (CommandProcessingResult, error)
	UndoAccountTransfer(ctx context.Context, accountTransferID int64) (CommandProcessingResult, error)
}

// --- Handler Struct & Constructor ---

type AccountTransfersHandler struct {
	securityCtx  SecurityContext
	readService  AccountTransfersReadService
	writeService CommandWriteService
}

func NewAccountTransfersHandler(
	securityCtx SecurityContext,
	readService AccountTransfersReadService,
	writeService CommandWriteService,
) *AccountTransfersHandler {
	return &AccountTransfersHandler{
		securityCtx:  securityCtx,
		readService:  readService,
		writeService: writeService,
	}
}

// RegisterRoutes attaches all endpoints to a standard Go 1.22+ ServeMux.
func (h *AccountTransfersHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/accounttransfers/template", h.Template)
	mux.HandleFunc("POST /v1/accounttransfers", h.Create)
	mux.HandleFunc("GET /v1/accounttransfers", h.RetrieveAll)
	mux.HandleFunc("GET /v1/accounttransfers/{transferId}", h.RetrieveOne)
	mux.HandleFunc("GET /v1/accounttransfers/templateRefundByTransfer", h.TemplateRefundByTransfer)
	mux.HandleFunc("POST /v1/accounttransfers/refundByTransfer", h.TemplateRefundByTransferPost)
	mux.HandleFunc("POST /v1/accounttransfers/{accountTransferId}", h.AccountTransferOperation)
}

// --- HTTP Handlers ---

func (h *AccountTransfersHandler) Template(w http.ResponseWriter, r *http.Request) {
	if err := h.securityCtx.ValidateHasReadPermission(r.Context(), AccountTransferResourceName); err != nil {
		writeError(w, http.StatusForbidden, err)
		return
	}

	params := parseAccountTransSearchParam(r)
	data, err := h.readService.RetrieveTemplate(r.Context(), params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, data)
}

func (h *AccountTransfersHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req AccountTransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	result, err := h.writeService.CreateAccountTransfer(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *AccountTransfersHandler) RetrieveAll(w http.ResponseWriter, r *http.Request) {
	if err := h.securityCtx.ValidateHasReadPermission(r.Context(), AccountTransferResourceName); err != nil {
		writeError(w, http.StatusForbidden, err)
		return
	}

	q := r.URL.Query()
	searchParams := SearchParameters{
		ExternalID: q.Get("externalId"),
		Offset:     parseQueryInt(q.Get("offset")),
		Limit:      parseQueryInt(q.Get("limit")),
		OrderBy:    q.Get("orderBy"),
		SortOrder:  q.Get("sortOrder"),
	}
	accountDetailID := parseQueryInt64(q.Get("accountDetailId"))

	page, err := h.readService.RetrieveAll(r.Context(), searchParams, accountDetailID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, page)
}

func (h *AccountTransfersHandler) RetrieveOne(w http.ResponseWriter, r *http.Request) {
	if err := h.securityCtx.ValidateHasReadPermission(r.Context(), AccountTransferResourceName); err != nil {
		writeError(w, http.StatusForbidden, err)
		return
	}

	transferID, err := strconv.ParseInt(r.PathValue("transferId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid transferId"))
		return
	}

	data, err := h.readService.RetrieveOne(r.Context(), transferID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, data)
}

func (h *AccountTransfersHandler) TemplateRefundByTransfer(w http.ResponseWriter, r *http.Request) {
	if err := h.securityCtx.ValidateHasReadPermission(r.Context(), AccountTransferResourceName); err != nil {
		writeError(w, http.StatusForbidden, err)
		return
	}

	params := parseAccountTransSearchParam(r)
	data, err := h.readService.RetrieveRefundByTransferTemplate(r.Context(), params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, data)
}

func (h *AccountTransfersHandler) TemplateRefundByTransferPost(w http.ResponseWriter, r *http.Request) {
	var req AccountTransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	result, err := h.writeService.RefundByTransfer(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *AccountTransfersHandler) AccountTransferOperation(w http.ResponseWriter, r *http.Request) {
	transferID, err := strconv.ParseInt(r.PathValue("accountTransferId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid accountTransferId"))
		return
	}

	commandParam := r.URL.Query().Get("command")
	switch commandParam {
	case "undo":
		result, err := h.writeService.UndoAccountTransfer(r.Context(), transferID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, result)
	default:
		writeError(w, http.StatusBadRequest, errors.New("unsupported command: "+commandParam))
	}
}

// --- Helper Functions ---

func parseAccountTransSearchParam(r *http.Request) AccountTransSearchParam {
	q := r.URL.Query()
	return AccountTransSearchParam{
		FromOfficeID:    parseQueryInt64(q.Get("fromOfficeId")),
		FromClientID:    parseQueryInt64(q.Get("fromClientId")),
		FromAccountID:   parseQueryInt64(q.Get("fromAccountId")),
		FromAccountType: parseQueryInt(q.Get("fromAccountType")),
		ToOfficeID:      parseQueryInt64(q.Get("toOfficeId")),
		ToClientID:      parseQueryInt64(q.Get("toClientId")),
		ToAccountID:     parseQueryInt64(q.Get("toAccountId")),
		ToAccountType:   parseQueryInt(q.Get("toAccountType")),
	}
}

func parseQueryInt(val string) *int {
	if val == "" {
		return nil
	}
	v, err := strconv.Atoi(val)
	if err != nil {
		return nil
	}
	return &v
}

func parseQueryInt64(val string) *int64 {
	if val == "" {
		return nil
	}
	v, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return nil
	}
	return &v
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
