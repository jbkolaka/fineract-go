package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/contentstore"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/httpkit"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/config"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/notifsvc"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/store/postgres"
)

type Server struct {
	store         *postgres.Store
	notifications *notifsvc.NotificationService
	events        *notifsvc.EventService
	documents     *notifsvc.DocumentService
	smsInterop    *notifsvc.SMSAndInteropService
	security      *security.PlatformSecurityContext
}

func New(cfg config.Config, store *postgres.Store, cs contentstore.ContentStore) *Server {
	var pub notifsvc.EventPublisher = notifsvc.NoopPublisher{}
	switch cfg.EventBroker {
	case "log":
		pub = notifsvc.LogPublisher{}
	case "webhook":
		pub = notifsvc.NewWebhookPublisher(cfg.WebhookURL, []byte(cfg.WebhookSecret), nil)
	}
	return &Server{
		store:         store,
		notifications: notifsvc.NewNotificationService(store),
		events:        notifsvc.NewEventService(store, pub),
		documents:     notifsvc.NewDocumentService(store, cs),
		smsInterop:    notifsvc.NewSMSAndInteropService(store),
		security:      security.NewPlatformSecurityContext([]byte(cfg.TokenSecret)),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpkit.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := s.store.Pool.Ping(ctx); err != nil {
			httpkit.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}
		httpkit.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	// In-app Notifications
	mux.HandleFunc("GET /v1/notifications", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		unread := r.URL.Query().Get("isRead") == "false"
		res, err := s.notifications.List(r.Context(), u, unread, queryInt32(r, "limit", 50), queryInt32(r, "offset", 0))
		respond(w, res, err)
	}))
	mux.HandleFunc("PUT /v1/notifications", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		if err := s.notifications.MarkAllRead(r.Context(), u); err != nil {
			httpkit.WriteError(w, err)
			return
		}
		httpkit.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
	}))
	mux.HandleFunc("POST /v1/notifications", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		var body struct {
			ObjectType   string  `json:"objectType"`
			ObjectID     int64   `json:"objectId"`
			Action       string  `json:"action"`
			Content      string  `json:"content"`
			RecipientIDs []int64 `json:"recipientIds"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			httpkit.WriteError(w, &core.InvalidJsonException{})
			return
		}
		res, err := s.notifications.Create(r.Context(), u, body.ObjectType, body.ObjectID, body.Action, body.Content, body.RecipientIDs)
		respond(w, res, err)
	}))

	// External Event Configuration
	mux.HandleFunc("GET /v1/externalevents/configuration", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.events.ListConfigs(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("PUT /v1/externalevents/configuration", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		var body struct {
			ExternalEventConfigurations map[string]bool `json:"externalEventConfigurations"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			httpkit.WriteError(w, &core.InvalidJsonException{})
			return
		}
		if err := s.events.UpdateConfigs(r.Context(), u, body.ExternalEventConfigurations); err != nil {
			httpkit.WriteError(w, err)
			return
		}
		httpkit.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
	}))

	// Documents
	mux.HandleFunc("GET /v1/{entityType}/{entityId}/documents", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		entityID, err := httpkit.ParseInt64Param(r.PathValue("entityId"), "entityId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.documents.List(r.Context(), u, r.PathValue("entityType"), entityID)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/{entityType}/{entityId}/documents", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		entityID, err := httpkit.ParseInt64Param(r.PathValue("entityId"), "entityId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		if err := r.ParseMultipartForm(notifsvc.MaxDocumentBytes); err != nil {
			httpkit.WriteError(w, &core.PlatformApiDataValidationException{
				Errors: []core.ApiParameterError{core.ParameterError("validation.msg.document.multipart.invalid", "Invalid multipart upload.", "file")},
			})
			return
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			httpkit.WriteError(w, &core.PlatformApiDataValidationException{
				Errors: []core.ApiParameterError{core.ParameterError("validation.msg.document.file.required", "file field is required.", "file")},
			})
			return
		}
		defer func() { _ = file.Close() }()
		name := r.FormValue("name")
		if name == "" {
			name = header.Filename
		}
		ct := header.Header.Get("Content-Type")
		res, err := s.documents.Upload(r.Context(), u, r.PathValue("entityType"), entityID, r.PathValue("entityId"), name, header.Filename, ct, r.FormValue("description"), file)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/{entityType}/{entityId}/documents/{documentId}/attachment", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		docID, err := httpkit.ParseInt64Param(r.PathValue("documentId"), "documentId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		meta, rc, err := s.documents.OpenAttachment(r.Context(), u, docID)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		defer func() { _ = rc.Close() }()
		w.Header().Set("Content-Type", meta.Type)
		w.Header().Set("Content-Disposition", `attachment; filename="`+meta.FileName+`"`)
		w.WriteHeader(http.StatusOK)
		_, _ = io.Copy(w, rc)
	}))

	// SMS, Credit Bureaus & Interoperation
	mux.HandleFunc("GET /v1/sms", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.smsInterop.ListSMS(r.Context(), u, queryInt32(r, "limit", 50), queryInt32(r, "offset", 0))
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/sms", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.smsInterop.QueueSMS(r.Context(), u, cmd)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/CreditBureauConfiguration", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.smsInterop.ListCreditBureaus(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/interoperation/parties/{idType}/{idValue}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.smsInterop.GetInteropParty(r.Context(), u, r.PathValue("idType"), r.PathValue("idValue"))
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/interoperation/parties/{idType}/{idValue}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		var body struct {
			AccountID   int64  `json:"accountId"`
			SubValue    string `json:"subIdOrType"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			httpkit.WriteError(w, &core.InvalidJsonException{})
			return
		}
		res, err := s.smsInterop.RegisterInteropParty(r.Context(), u, r.PathValue("idType"), r.PathValue("idValue"), body.AccountID, body.SubValue)
		respond(w, res, err)
	}))

	return httpkit.RecoverMiddleware(httpkit.ContextMiddleware(mux))
}

func (s *Server) withAuth(fn func(http.ResponseWriter, *http.Request, *security.AuthenticatedUser)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := s.security.AuthenticatedUser(r.Header.Get("Authorization"))
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		fn(w, r, user)
	}
}

func readCmd(r *http.Request) (*core.JsonCommand, error) {
	b, err := io.ReadAll(io.LimitReader(r.Body, (1<<20)+1))
	if err != nil || len(b) > 1<<20 {
		return nil, &core.InvalidJsonException{}
	}
	return core.NewJsonCommand(string(b))
}

func queryInt32(r *http.Request, key string, fallback int32) int32 {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return int32(v)
}

func respond(w http.ResponseWriter, data any, err error) {
	if err != nil {
		httpkit.WriteError(w, err)
		return
	}
	httpkit.WriteJSON(w, http.StatusOK, data)
}
