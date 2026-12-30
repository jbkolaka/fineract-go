package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// --- Domain & Service Interfaces ---

type SQLValidator interface {
	Validate(input string) error
}

type StandingInstructionReadService interface {
	RetrieveTemplate(ctx context.Context, params StandingInstructionSearchParam) (StandingInstructionData, error)
	RetrieveAll(ctx context.Context, dto StandingInstructionDTO) (Page[StandingInstructionData], error)
	RetrieveOne(ctx context.Context, standingInstructionID int64) (StandingInstructionData, error)
}

type StandingInstructionAccountTransfersReadService interface {
	RetrieveByStandingInstruction(ctx context.Context, standingInstructionID int64, search SearchParameters) (Page[AccountTransferData], error)
}

type StandingInstructionCommandDispatcher interface {
	Create(ctx context.Context, req StandingInstructionCreationRequest) (StandingInstructionCreateResponse, error)
	Update(ctx context.Context, req StandingInstructionUpdateRequest) (StandingInstructionUpdateResponse, error)
	Delete(ctx context.Context, req StandingInstructionDeleteRequest) (StandingInstructionDeleteResponse, error)
}

// --- Handler Struct & Constructor ---

type StandingInstructionHandler struct {
	readService          StandingInstructionReadService
	accountTransfersRead StandingInstructionAccountTransfersReadService
	sqlValidator         SQLValidator
	dispatcher           StandingInstructionCommandDispatcher
}

func NewStandingInstructionHandler(
	readService StandingInstructionReadService,
	accountTransfersRead StandingInstructionAccountTransfersReadService,
	sqlValidator SQLValidator,
	dispatcher StandingInstructionCommandDispatcher,
) *StandingInstructionHandler {
	return &StandingInstructionHandler{
		readService:          readService,
		accountTransfersRead: accountTransfersRead,
		sqlValidator:         sqlValidator,
		dispatcher:           dispatcher,
	}
}

func (h *StandingInstructionHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/standinginstructions/template", h.Template)
	mux.HandleFunc("POST /v1/standinginstructions", h.Create)
	mux.HandleFunc("PUT /v1/standinginstructions/{standingInstructionId}", h.Update)
	mux.HandleFunc("GET /v1/standinginstructions", h.RetrieveAll)
	mux.HandleFunc("GET /v1/standinginstructions/{standingInstructionId}", h.RetrieveOne)
}

// --- HTTP Handlers ---

func (h *StandingInstructionHandler) Template(w http.ResponseWriter, r *http.Request) {
	params := parseStandingInstructionSearchParam(r)
	data, err := h.readService.RetrieveTemplate(r.Context(), params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, data)
}

func (h *StandingInstructionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var creationReq StandingInstructionCreationRequest
	if err := json.NewDecoder(r.Body).Decode(&creationReq); err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid JSON payload"))
		return
	}

	resp, err := h.dispatcher.Create(r.Context(), creationReq)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *StandingInstructionHandler) Update(w http.ResponseWriter, r *http.Request) {
	standingInstructionID, err := strconv.ParseInt(r.PathValue("standingInstructionId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid standingInstructionId"))
		return
	}

	commandParam := r.URL.Query().Get("command")
	switch {
	case strings.EqualFold(commandParam, "update"):
		var updatesReq StandingInstructionUpdateRequest
		if err := json.NewDecoder(r.Body).Decode(&updatesReq); err != nil && !errors.Is(err, io.EOF) {
			writeError(w, http.StatusBadRequest, errors.New("invalid JSON payload"))
			return
		}
		if err == io.EOF {
			writeError(w, http.StatusBadRequest, errors.New("request body is required for update"))
			return
		}

		updatesReq.ID = &standingInstructionID
		resp, err := h.dispatcher.Update(r.Context(), updatesReq)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, resp)

	case strings.EqualFold(commandParam, "delete"):
		deleteReq := StandingInstructionDeleteRequest{ID: &standingInstructionID}
		deleted, err := h.dispatcher.Delete(r.Context(), deleteReq)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		resp := StandingInstructionUpdateResponse{
			ResourceID: deleted.ResourceID,
			Changes:    deleted.Changes,
		}
		writeJSON(w, http.StatusOK, resp)

	default:
		writeError(w, http.StatusBadRequest, errors.New("unrecognized query parameter 'command': expected 'update' or 'delete'"))
	}
}

func (h *StandingInstructionHandler) RetrieveAll(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	externalID := q.Get("externalId")
	orderBy := q.Get("orderBy")
	sortOrder := q.Get("sortOrder")

	if err := h.validateSQLInputs(orderBy, sortOrder, externalID); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	searchParams := SearchParameters{
		ExternalID: externalID,
		Offset:     parseQueryInt(q.Get("offset")),
		Limit:      parseQueryInt(q.Get("limit")),
		OrderBy:    orderBy,
		SortOrder:  sortOrder,
	}

	dto := StandingInstructionDTO{
		SearchParameters: searchParams,
		TransferType:     parseQueryInt(q.Get("transferType")),
		ClientName:       q.Get("clientName"),
		ClientID:         parseQueryInt64(q.Get("clientId")),
		FromAccountID:    parseQueryInt64(q.Get("fromAccountId")),
		FromAccountType:  parseQueryInt(q.Get("fromAccountType")),
	}

	page, err := h.readService.RetrieveAll(r.Context(), dto)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, page)
}

func (h *StandingInstructionHandler) RetrieveOne(w http.ResponseWriter, r *http.Request) {
	standingInstructionID, err := strconv.ParseInt(r.PathValue("standingInstructionId"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, errors.New("invalid standingInstructionId"))
		return
	}

	q := r.URL.Query()
	externalID := q.Get("externalId")
	orderBy := q.Get("orderBy")
	sortOrder := q.Get("sortOrder")

	if err := h.validateSQLInputs(orderBy, sortOrder); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	data, err := h.readService.RetrieveOne(r.Context(), standingInstructionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	searchParams := SearchParameters{
		ExternalID: externalID,
		Offset:     parseQueryInt(q.Get("offset")),
		Limit:      parseQueryInt(q.Get("limit")),
		OrderBy:    orderBy,
		SortOrder:  sortOrder,
	}

	associations := extractAssociations(q.Get("associations"))
	if len(associations) > 0 {
		if associations["all"] {
			associations["transactions"] = true
			associations["template"] = true
		}

		if associations["transactions"] {
			transfers, err := h.accountTransfersRead.RetrieveByStandingInstruction(r.Context(), standingInstructionID, searchParams)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err)
				return
			}
			data = data.WithTransferData(transfers)
		}

		if associations["template"] {
			templateParams := StandingInstructionSearchParam{
				FromOfficeID:  data.FromClient.OfficeID,
				FromClientID:  data.FromClient.ID,
				FromAccountID: data.FromAccount.ID,
				FromAccountType: func() *int {
					if v := data.FromAccountTypeEnum(); v != nil {
						i := v.Value()
						return &i
					}
					return nil
				}(),
				ToOfficeID:  data.ToClient.OfficeID,
				ToClientID:  data.ToClient.ID,
				ToAccountID: data.ToAccount.ID,
				ToAccountType: func() *int {
					if v := data.ToAccountTypeEnum(); v != nil {
						i := v.Value()
						return &i
					}
					return nil
				}(),
				TransferType: func() *int {
					if v := data.TransferTypeEnum(); v != nil {
						i := v.Value()
						return &i
					}
					return nil
				}(),
			}
			templateData, err := h.readService.RetrieveTemplate(r.Context(), templateParams)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err)
				return
			}
			data = data.WithTemplateData(templateData)
		}
	}

	writeJSON(w, http.StatusOK, data)
}

// --- Helper Functions ---

func (h *StandingInstructionHandler) validateSQLInputs(inputs ...string) error {
	if h.sqlValidator == nil {
		return nil
	}
	for _, in := range inputs {
		if in != "" {
			if err := h.sqlValidator.Validate(in); err != nil {
				return err
			}
		}
	}
	return nil
}

func extractAssociations(raw string) map[string]bool {
	result := make(map[string]bool)
	if raw == "" {
		return result
	}
	for _, item := range strings.Split(raw, ",") {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			result[trimmed] = true
		}
	}
	return result
}

func parseStandingInstructionSearchParam(r *http.Request) StandingInstructionSearchParam {
	q := r.URL.Query()
	return StandingInstructionSearchParam{
		FromOfficeID:    parseQueryInt64(q.Get("fromOfficeId")),
		FromClientID:    parseQueryInt64(q.Get("fromClientId")),
		FromAccountID:   parseQueryInt64(q.Get("fromAccountId")),
		FromAccountType: parseQueryInt(q.Get("fromAccountType")),
		ToOfficeID:      parseQueryInt64(q.Get("toOfficeId")),
		ToClientID:      parseQueryInt64(q.Get("toClientId")),
		ToAccountID:     parseQueryInt64(q.Get("toAccountId")),
		ToAccountType:   parseQueryInt(q.Get("toAccountType")),
		TransferType:    parseQueryInt(q.Get("transferType")),
	}
}
