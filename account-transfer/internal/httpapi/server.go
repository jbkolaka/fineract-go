package httpapi

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/config"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/transfersvc"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/httpkit"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

type Server struct {
	store                *postgres.Store
	transfers            *transfersvc.TransferService
	standingInstructions *transfersvc.StandingInstructionService
	investors            *transfersvc.InvestorService
	security             *security.PlatformSecurityContext
}

func New(cfg config.Config, store *postgres.Store) *Server {
	var saga transfersvc.SagaExecutor
	if cfg.SavingsServiceURL != "" || cfg.LoanServiceURL != "" {
		saga = transfersvc.NewHTTPSagaExecutor(cfg.SavingsServiceURL, cfg.LoanServiceURL, nil)
	}
	return &Server{
		store:                store,
		transfers:            transfersvc.NewTransferService(store, saga),
		standingInstructions: transfersvc.NewStandingInstructionService(store),
		investors:            transfersvc.NewInvestorService(store),
		security:             security.NewPlatformSecurityContext([]byte(cfg.TokenSecret)),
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

	// Account Transfers
	mux.HandleFunc("GET /v1/accounttransfers", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.transfers.ListTransfers(r.Context(), u, queryInt32(r, "limit", 50), queryInt32(r, "offset", 0))
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/accounttransfers", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.transfers.CreateTransfer(r.Context(), u, cmd, transfersvc.TransferTypeAccountTransfer)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/accounttransfers/refundByTransfer", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.transfers.CreateTransfer(r.Context(), u, cmd, transfersvc.TransferTypeRefundByTransfer)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/accounttransfers/{transferId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("transferId"), "transferId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.transfers.GetTransfer(r.Context(), u, id)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/accounttransfers/{transferId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("transferId"), "transferId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		cmd := r.URL.Query().Get("command")
		if cmd != "undo" {
			httpkit.WriteError(w, &core.UnrecognizedQueryParamException{Key: "command", Value: cmd, SupportedValues: []any{"undo"}})
			return
		}
		res, err := s.transfers.UndoTransfer(r.Context(), u, id)
		respond(w, res, err)
	}))

	// Standing Instructions
	mux.HandleFunc("GET /v1/standinginstructions", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.standingInstructions.List(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/standinginstructions", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.standingInstructions.Create(r.Context(), u, cmd)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/standinginstructions/{standingInstructionId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("standingInstructionId"), "standingInstructionId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.standingInstructions.Get(r.Context(), u, id)
		respond(w, res, err)
	}))
	mux.HandleFunc("PUT /v1/standinginstructions/{standingInstructionId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("standingInstructionId"), "standingInstructionId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		command := r.URL.Query().Get("command")
		if command == "delete" {
			res, err := s.standingInstructions.Delete(r.Context(), u, id)
			respond(w, res, err)
			return
		}
		res, err := s.standingInstructions.UpdateStatus(r.Context(), u, id, command)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/standinginstructionrunhistory", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		var siID int64
		if raw := r.URL.Query().Get("standingInstructionId"); raw != "" {
			parsed, err := httpkit.ParseInt64Param(raw, "standingInstructionId")
			if err != nil {
				httpkit.WriteError(w, err)
				return
			}
			siID = parsed
		}
		res, err := s.standingInstructions.ListHistory(r.Context(), u, siID, queryInt32(r, "limit", 50), queryInt32(r, "offset", 0))
		respond(w, res, err)
	}))

	// External Asset Owners / Investor Transfers
	mux.HandleFunc("GET /v1/external-asset-owners/transfers", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		var loanID int64
		if raw := r.URL.Query().Get("loanId"); raw != "" {
			parsed, err := httpkit.ParseInt64Param(raw, "loanId")
			if err != nil {
				httpkit.WriteError(w, err)
				return
			}
			loanID = parsed
		}
		res, err := s.investors.ListTransfers(r.Context(), u, loanID)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/external-asset-owners/transfers/loans/{loanId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		loanID, err := httpkit.ParseInt64Param(r.PathValue("loanId"), "loanId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.investors.ListTransfers(r.Context(), u, loanID)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/external-asset-owners/transfers/loans/{loanId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		loanID, err := httpkit.ParseInt64Param(r.PathValue("loanId"), "loanId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.investors.InitiateSale(r.Context(), u, loanID, cmd)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/external-asset-owners/transfers/external-id/{externalId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.investors.GetTransferByExternalID(r.Context(), u, r.PathValue("externalId"))
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/external-asset-owners/transfers/{id}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("id"), "id")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.investors.TransitionTransfer(r.Context(), u, id, r.URL.Query().Get("command"))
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
