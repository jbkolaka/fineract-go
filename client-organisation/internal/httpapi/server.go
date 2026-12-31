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

	"github.com/jbkolaka/fineract-go/client-organisation/internal/config"
	officedata "github.com/jbkolaka/fineract-go/client-organisation/internal/organisation/office/data"
	officeservice "github.com/jbkolaka/fineract-go/client-organisation/internal/organisation/office/service"
	staffservice "github.com/jbkolaka/fineract-go/client-organisation/internal/organisation/staff/service"
	wdservice "github.com/jbkolaka/fineract-go/client-organisation/internal/organisation/workingdays/service"
	clientapi "github.com/jbkolaka/fineract-go/client-organisation/pkg/portfolio/client/api"
	clientservice "github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/client/service"
	groupservice "github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/group/service"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/httpkit"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

const maxRequestBody = 1 << 20

// Server translates OfficesApiResource and ClientsApiResource to net/http.
type Server struct {
	cfg           config.Config
	store         *postgres.Store
	officeService *officeservice.OfficeService
	clientService *clientservice.ClientService
	staffService  *staffservice.StaffService
	workingDays   *wdservice.WorkingDaysService
	groupService  *groupservice.GroupService
	idNoteService *clientservice.IdentifierAndNoteService
	security      *security.PlatformSecurityContext
}

func New(cfg config.Config, store *postgres.Store) *Server {
	officeService := officeservice.NewOfficeService(store)
	return &Server{
		cfg:           cfg,
		store:         store,
		officeService: officeService,
		clientService: clientservice.NewClientService(store, officeService),
		staffService:  staffservice.NewStaffService(store),
		workingDays:   wdservice.NewWorkingDaysService(store),
		groupService:  groupservice.NewGroupService(store),
		idNoteService: clientservice.NewIdentifierAndNoteService(store),
		security:      security.NewPlatformSecurityContext([]byte(cfg.TokenSecret)),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /readyz", s.readyz)

	// OfficesApiResource
	mux.HandleFunc("GET /v1/offices", s.withAuth(s.retrieveOffices))
	mux.HandleFunc("GET /v1/offices/template", s.withAuth(s.retrieveOfficeTemplate))
	mux.HandleFunc("POST /v1/offices", s.withAuth(s.createOffice))
	mux.HandleFunc("GET /v1/offices/{officeId}", s.withAuth(s.retrieveOffice))
	mux.HandleFunc("GET /v1/offices/external-id/{externalId}", s.withAuth(s.retrieveOfficeByExternalID))
	mux.HandleFunc("PUT /v1/offices/{officeId}", s.withAuth(s.updateOffice))
	mux.HandleFunc("PUT /v1/offices/external-id/{externalId}", s.withAuth(s.updateOfficeByExternalID))

	// ClientsApiResource
	mux.HandleFunc("GET /v1/clients/template", s.withAuth(s.retrieveClientTemplate))
	mux.HandleFunc("GET /v1/clients", s.withAuth(s.retrieveClients))
	mux.HandleFunc("POST /v1/clients", s.withAuth(s.createClient))
	mux.HandleFunc("GET /v1/clients/{clientId}", s.withAuth(s.retrieveClient))
	mux.HandleFunc("GET /v1/clients/external-id/{externalId}", s.withAuth(s.retrieveClientByExternalID))
	mux.HandleFunc("PUT /v1/clients/{clientId}", s.withAuth(s.updateClient))
	mux.HandleFunc("DELETE /v1/clients/{clientId}", s.withAuth(s.deleteClient))
	mux.HandleFunc("POST /v1/clients/{clientId}", s.withAuth(s.applyClientCommand))
	mux.HandleFunc("PUT /v1/clients/external-id/{externalId}", s.withAuth(s.updateClientByExternalID))
	mux.HandleFunc("DELETE /v1/clients/external-id/{externalId}", s.withAuth(s.deleteClientByExternalID))
	mux.HandleFunc("POST /v1/clients/external-id/{externalId}", s.withAuth(s.applyClientCommandByExternalID))

	// StaffApiResource
	mux.HandleFunc("GET /v1/staff", s.withAuth(s.listStaff))
	mux.HandleFunc("POST /v1/staff", s.withAuth(s.createStaff))
	mux.HandleFunc("GET /v1/staff/{staffId}", s.withAuth(s.getStaff))
	mux.HandleFunc("PUT /v1/staff/{staffId}", s.withAuth(s.updateStaff))

	// WorkingDaysApiResource
	mux.HandleFunc("GET /v1/workingdays", s.withAuth(s.getWorkingDays))
	mux.HandleFunc("PUT /v1/workingdays", s.withAuth(s.updateWorkingDays))

	// GroupsApiResource
	mux.HandleFunc("GET /v1/groups", s.withAuth(s.listGroups))
	mux.HandleFunc("POST /v1/groups", s.withAuth(s.createGroup))
	mux.HandleFunc("GET /v1/groups/{groupId}", s.withAuth(s.getGroup))
	mux.HandleFunc("POST /v1/groups/{groupId}", s.withAuth(s.applyGroupCommand))

	// ClientIdentifiersApiResource & Client Notes
	mux.HandleFunc("GET /v1/clients/{clientId}/identifiers", s.withAuth(s.listClientIdentifiers))
	mux.HandleFunc("POST /v1/clients/{clientId}/identifiers", s.withAuth(s.createClientIdentifier))
	mux.HandleFunc("DELETE /v1/clients/{clientId}/identifiers/{identifierId}", s.withAuth(s.deleteClientIdentifier))
	mux.HandleFunc("GET /v1/clients/{clientId}/notes", s.withAuth(s.listClientNotes))
	mux.HandleFunc("POST /v1/clients/{clientId}/notes", s.withAuth(s.createClientNote))
	mux.HandleFunc("DELETE /v1/clients/{clientId}/notes/{noteId}", s.withAuth(s.deleteClientNote))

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

func queryInt32(r *http.Request, name string) (*int32, error) {
	v, err := queryInt(r, name)
	if v == nil || err != nil {
		return nil, err
	}
	x := int32(*v)
	return &x, nil
}

// ---- Offices handlers ----

func (s *Server) retrieveOffices(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("OFFICE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	includeAll, err := queryBool(r, "includeAllOffices")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.officeService.RetrieveOffices(r.Context(), user, includeAll,
		r.URL.Query().Get("orderBy"), r.URL.Query().Get("sortOrder"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveOfficeTemplate(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("OFFICE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.officeService.RetrieveNewOfficeTemplate(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) createOffice(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasCreatePermission("OFFICE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var officeReq officedata.OfficeCreateRequest
	if err := officeReq.FromCommand(cmd); err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.officeService.CreateOffice(r.Context(), user, officeReq)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveOffice(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("OFFICE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "officeId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	template, err := queryBool(r, "template")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.officeService.RetrieveOffice(r.Context(), id, template)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveOfficeByExternalID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasReadPermission("OFFICE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	template, err := queryBool(r, "template")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.officeService.RetrieveOfficeByExternalID(r.Context(), r.PathValue("externalId"), template)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) updateOffice(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasUpdatePermission("OFFICE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := pathInt64(r, "officeId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var req officedata.OfficeUpdateRequest
	if err := req.FromCommand(cmd); err != nil {
		s.writeError(w, r, err)
		return
	}
	req.ID = id
	result, err := s.officeService.UpdateOffice(r.Context(), user, req)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) updateOfficeByExternalID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasUpdatePermission("OFFICE"); err != nil {
		s.writeError(w, r, err)
		return
	}
	office, err := s.officeService.RetrieveOfficeByExternalID(r.Context(), r.PathValue("externalId"), false)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var req officedata.OfficeUpdateRequest
	if err := req.FromCommand(cmd); err != nil {
		s.writeError(w, r, err)
		return
	}
	req.ID = *office.ID
	result, err := s.officeService.UpdateOffice(r.Context(), user, req)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// ---- Client handlers ----

func (s *Server) retrieveClients(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	q := r.URL.Query()
	officeID, err := queryInt64(r, "officeId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	offset, err := queryInt32(r, "offset")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	limit, err := queryInt32(r, "limit")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	legalForm, err := queryInt(r, "legalForm")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	staffID, err := queryInt64(r, "staffId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	orphansOnly, err := queryBool(r, "orphansOnly")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	params := clientservice.ClientSearchParameters{
		OfficeID:       officeID,
		ExternalID:     q.Get("externalId"),
		DisplayName:    q.Get("displayName"),
		Firstname:      q.Get("firstName"),
		Lastname:       q.Get("lastName"),
		Status:         q.Get("status"),
		UnderHierarchy: q.Get("underHierarchy"),
		Offset:         offset,
		Limit:          limit,
		OrderBy:        q.Get("orderBy"),
		SortOrder:      q.Get("sortOrder"),
		OrphansOnly:    orphansOnly,
		LegalForm:      legalForm,
		StaffID:        staffID,
	}
	items, total, err := s.clientService.RetrieveClients(r.Context(), user, params)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"totalFilteredRecords": total,
		"pageItems":            items,
	})
}

func (s *Server) retrieveClientTemplate(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	officeID, err := queryInt64(r, "officeId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.clientService.RetrieveClientTemplate(r.Context(), user, officeID, r.URL.Query().Get("commandParam"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) createClient(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.clientService.CreateClient(r.Context(), user, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveClient(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "clientId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	template, err := queryBool(r, "template")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.clientService.RetrieveClient(r.Context(), user, id, template)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) retrieveClientByExternalID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	template, err := queryBool(r, "template")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.clientService.RetrieveClientByExternalID(r.Context(), user, r.PathValue("externalId"), template)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) updateClient(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "clientId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.clientService.UpdateClient(r.Context(), user, id, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) updateClientByExternalID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasUpdatePermission(clientapi.ClientResourceName); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := s.clientService.RetrieveClientIDByExternalID(r.Context(), r.PathValue("externalId"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.clientService.UpdateClient(r.Context(), user, id, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) deleteClient(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "clientId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.clientService.DeleteClient(r.Context(), user, id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) deleteClientByExternalID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := user.ValidateHasDeletePermission(clientapi.ClientResourceName); err != nil {
		s.writeError(w, r, err)
		return
	}
	id, err := s.clientService.RetrieveClientIDByExternalID(r.Context(), r.PathValue("externalId"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	result, err := s.clientService.DeleteClient(r.Context(), user, id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) applyClientCommand(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "clientId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.applyClientCommandForID(w, r, user, id)
}

func (s *Server) applyClientCommandByExternalID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := s.clientService.RetrieveClientIDByExternalID(r.Context(), r.PathValue("externalId"))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.applyClientCommandForID(w, r, user, id)
}

func (s *Server) applyClientCommandForID(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser, id int64) {
	command := strings.TrimSpace(r.URL.Query().Get("command"))
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	ctx := r.Context()
	var result *core.CommandProcessingResult
	switch {
	case strings.EqualFold(command, "activate"):
		result, err = s.clientService.ActivateClient(ctx, user, id, cmd)
	case strings.EqualFold(command, "assignStaff"):
		result, err = s.clientService.AssignStaff(ctx, user, id, cmd)
	case strings.EqualFold(command, "unassignStaff"):
		result, err = s.clientService.UnassignStaff(ctx, user, id, cmd)
	case strings.EqualFold(command, "close"):
		result, err = s.clientService.CloseClient(ctx, user, id, cmd)
	case strings.EqualFold(command, "reject"):
		result, err = s.clientService.RejectClient(ctx, user, id, cmd)
	case strings.EqualFold(command, "withdraw"):
		result, err = s.clientService.WithdrawClient(ctx, user, id, cmd)
	case strings.EqualFold(command, "reactivate"):
		result, err = s.clientService.ReActivateClient(ctx, user, id, cmd)
	case strings.EqualFold(command, "undoRejection"):
		result, err = s.clientService.UndoRejection(ctx, user, id, cmd)
	case strings.EqualFold(command, "undoWithdrawal"):
		result, err = s.clientService.UndoWithdrawal(ctx, user, id, cmd)
	default:
		err = &core.UnrecognizedQueryParamException{
			Key: "command", Value: command,
			SupportedValues: []any{"activate", "unassignStaff", "assignStaff", "close", "proposeTransfer", "withdrawTransfer",
				"acceptTransfer", "rejectTransfer", "updateSavingsAccount", "reject", "withdraw", "reactivate", "undoRejection", "undoWithdrawal"},
		}
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
