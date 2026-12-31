package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/httpkit"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/reporting/internal/config"
	"github.com/jbkolaka/fineract-go/reporting/internal/reportingsvc"
	"github.com/jbkolaka/fineract-go/reporting/internal/store/postgres"
)

type Server struct {
	store    *postgres.Store
	reports  *reportingsvc.ReportService
	adhoc    *reportingsvc.AdHocAndTemplateService
	surveys  *reportingsvc.SurveyService
	security *security.PlatformSecurityContext
}

func New(cfg config.Config, store *postgres.Store) *Server {
	return &Server{
		store:    store,
		reports:  reportingsvc.NewReportService(store),
		adhoc:    reportingsvc.NewAdHocAndTemplateService(store),
		surveys:  reportingsvc.NewSurveyService(store),
		security: security.NewPlatformSecurityContext([]byte(cfg.TokenSecret)),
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

	// Reports & Datatables
	mux.HandleFunc("GET /v1/reports", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.reports.ListReports(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/reports", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.reports.CreateReport(r.Context(), u, cmd)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/reports/{id}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("id"), "id")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.reports.GetReport(r.Context(), u, id)
		respond(w, res, err)
	}))
	mux.HandleFunc("DELETE /v1/reports/{id}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("id"), "id")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.reports.DeleteReport(r.Context(), u, id)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/datatables", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.reports.ListDatatables(r.Context(), u)
		respond(w, res, err)
	}))

	// Ad-Hoc Queries
	mux.HandleFunc("GET /v1/adhocquery", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.adhoc.ListAdHoc(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/adhocquery", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.adhoc.CreateAdHoc(r.Context(), u, cmd)
		respond(w, res, err)
	}))

	// Templates
	mux.HandleFunc("GET /v1/templates", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.adhoc.ListTemplates(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/templates", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.adhoc.CreateTemplate(r.Context(), u, cmd)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/templates/{templateId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("templateId"), "templateId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		var data map[string]any
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&data); err != nil {
			httpkit.WriteError(w, &core.InvalidJsonException{})
			return
		}
		rendered, err := s.adhoc.RenderTemplateByID(r.Context(), u, id, data)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(rendered))
	}))

	// SPM Surveys & Scorecards
	mux.HandleFunc("GET /v1/surveys", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.surveys.ListSurveys(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/surveys", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.surveys.CreateSurvey(r.Context(), u, cmd)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/surveys/scorecards/{surveyId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		surveyID, err := httpkit.ParseInt64Param(r.PathValue("surveyId"), "surveyId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.surveys.ListScorecards(r.Context(), u, surveyID)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/surveys/scorecards/{surveyId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		surveyID, err := httpkit.ParseInt64Param(r.PathValue("surveyId"), "surveyId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		var body struct {
			ClientID int64    `json:"clientId"`
			Values   []string `json:"values"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			httpkit.WriteError(w, &core.InvalidJsonException{})
			return
		}
		res, err := s.surveys.CreateScorecard(r.Context(), u, surveyID, body.ClientID, body.Values)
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

func respond(w http.ResponseWriter, data any, err error) {
	if err != nil {
		httpkit.WriteError(w, err)
		return
	}
	httpkit.WriteJSON(w, http.StatusOK, data)
}
