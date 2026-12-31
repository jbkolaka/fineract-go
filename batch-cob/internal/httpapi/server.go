package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/jbkolaka/fineract-go/batch-cob/internal/batchcobsvc"
	"github.com/jbkolaka/fineract-go/batch-cob/internal/config"
	"github.com/jbkolaka/fineract-go/batch-cob/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/httpkit"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

type Server struct {
	store    *postgres.Store
	audits   *batchcobsvc.CommandAuditService
	batches  *batchcobsvc.BatchService
	cob      *batchcobsvc.COBService
	jobs     *batchcobsvc.JobService
	security *security.PlatformSecurityContext
}

func New(cfg config.Config, store *postgres.Store) *Server {
	var dispatcher batchcobsvc.BatchDispatcher
	if len(cfg.BatchRoutes) > 0 {
		dispatcher = batchcobsvc.NewHTTPBatchDispatcher(cfg.BatchRoutes, nil)
	}
	return &Server{
		store:    store,
		audits:   batchcobsvc.NewCommandAuditService(store),
		batches:  batchcobsvc.NewBatchService(store, dispatcher),
		cob:      batchcobsvc.NewCOBService(store),
		jobs:     batchcobsvc.NewJobService(store),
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

	// Batch API
	mux.HandleFunc("POST /v1/batches", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		var reqs []batchcobsvc.BatchRequest
		if err := httpkit.DecodeJSONStrict(r, 4<<20, &reqs); err != nil {
			httpkit.WriteError(w, err)
			return
		}
		enclosing := r.URL.Query().Get("enclosingTransaction") == "true"
		res, err := s.batches.Execute(r.Context(), u, reqs, enclosing)
		respond(w, res, err)
	}))

	// Audits & Maker-Checkers
	mux.HandleFunc("GET /v1/audits", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.audits.ListAudits(r.Context(), u, queryInt32(r, "limit", 50), queryInt32(r, "offset", 0))
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/audits/{auditId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("auditId"), "auditId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.audits.GetAudit(r.Context(), u, id)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/makercheckers", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.audits.ListMakerCheckers(r.Context(), u, queryInt32(r, "limit", 50), queryInt32(r, "offset", 0))
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/makercheckers/{auditId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("auditId"), "auditId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.audits.DecideMakerChecker(r.Context(), u, id, r.URL.Query().Get("command"))
		respond(w, res, err)
	}))
	mux.HandleFunc("DELETE /v1/makercheckers/{auditId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("auditId"), "auditId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.audits.DeleteMakerChecker(r.Context(), u, id)
		respond(w, res, err)
	}))

	// COB Locks & Business Steps
	mux.HandleFunc("GET /v1/loans/locked", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.cob.ListLockedLoans(r.Context(), u, queryInt32(r, "limit", 50), queryInt32(r, "offset", 0))
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/internal/loans/{loanId}/place-lock/{lockOwner}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		loanID, err := httpkit.ParseInt64Param(r.PathValue("loanId"), "loanId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		cobDate := core.BusinessDateFromContext(r.Context(), core.BusinessDateTypeCOB)
		res, err := s.cob.PlaceLock(r.Context(), u, loanID, r.PathValue("lockOwner"), cobDate)
		respond(w, res, err)
	}))
	mux.HandleFunc("DELETE /v1/internal/loans/{loanId}/lock", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		loanID, err := httpkit.ParseInt64Param(r.PathValue("loanId"), "loanId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.cob.ReleaseLock(r.Context(), u, loanID)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/jobs/names", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.cob.ListConfiguredJobNames(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/jobs/{jobName}/steps", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.cob.GetBusinessSteps(r.Context(), u, r.PathValue("jobName"))
		respond(w, res, err)
	}))
	mux.HandleFunc("PUT /v1/jobs/{jobName}/steps", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		var body struct {
			BusinessSteps []batchcobsvc.BusinessStepData `json:"businessSteps"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			httpkit.WriteError(w, &core.InvalidJsonException{})
			return
		}
		if err := s.cob.ReplaceBusinessSteps(r.Context(), u, r.PathValue("jobName"), body.BusinessSteps); err != nil {
			httpkit.WriteError(w, err)
			return
		}
		httpkit.WriteJSON(w, http.StatusNoContent, nil)
	}))

	// Scheduler Jobs
	mux.HandleFunc("GET /v1/jobs", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.jobs.ListJobs(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/jobs", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.jobs.CreateJob(r.Context(), u, cmd)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/jobs/{jobId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		jobID, err := httpkit.ParseInt64Param(r.PathValue("jobId"), "jobId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		command := r.URL.Query().Get("command")
		if command != "executeJob" {
			httpkit.WriteError(w, &core.UnrecognizedQueryParamException{Key: "command", Value: command, SupportedValues: []any{"executeJob"}})
			return
		}
		res, err := s.jobs.ExecuteJob(r.Context(), u, jobID)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/jobs/{jobId}/runhistory", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		jobID, err := httpkit.ParseInt64Param(r.PathValue("jobId"), "jobId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.jobs.ListJobHistory(r.Context(), u, jobID, queryInt32(r, "limit", 50), queryInt32(r, "offset", 0))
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
