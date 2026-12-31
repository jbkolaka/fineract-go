package httpapi

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/httpkit"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/savings-shares/internal/config"
	fundsvc "github.com/jbkolaka/fineract-go/savings-shares/internal/portfolio/fund/service"
	savingssvc "github.com/jbkolaka/fineract-go/savings-shares/pkg/portfolio/savings/service"
	sharesvc "github.com/jbkolaka/fineract-go/savings-shares/internal/portfolio/shareaccounts/service"
	"github.com/jbkolaka/fineract-go/savings-shares/internal/store/postgres"
)

type Server struct {
	store    *postgres.Store
	funds    *fundsvc.FundService
	savings  *savingssvc.SavingsService
	shares   *sharesvc.ShareService
	security *security.PlatformSecurityContext
}

func New(cfg config.Config, store *postgres.Store) *Server {
	return &Server{
		store:    store,
		funds:    fundsvc.NewFundService(store),
		savings:  savingssvc.NewSavingsService(store),
		shares:   sharesvc.NewShareService(store),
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

	// Funds
	mux.HandleFunc("GET /v1/funds", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.funds.ListFunds(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/funds", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.funds.CreateFund(r.Context(), u, cmd)
		respond(w, res, err)
	}))

	// Savings Products & Accounts
	mux.HandleFunc("GET /v1/savingsproducts", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.savings.ListProducts(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/savingsproducts", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.savings.CreateProduct(r.Context(), u, cmd)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/savingsaccounts", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.savings.ListAccounts(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/savingsaccounts", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.savings.CreateAccount(r.Context(), u, cmd)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/savingsaccounts/{accountId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("accountId"), "accountId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.savings.GetAccount(r.Context(), u, id)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/savingsaccounts/{accountId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("accountId"), "accountId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.savings.TransitionStatus(r.Context(), u, id, r.URL.Query().Get("command"))
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/savingsaccounts/{accountId}/transactions", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("accountId"), "accountId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.savings.ListTransactions(r.Context(), u, id)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/savingsaccounts/{accountId}/transactions", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("accountId"), "accountId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.savings.PostTransaction(r.Context(), u, id, r.URL.Query().Get("command"), cmd)
		respond(w, res, err)
	}))

	// Share Products & Accounts
	mux.HandleFunc("GET /v1/products/share", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.shares.ListProducts(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/products/share", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.shares.CreateProduct(r.Context(), u, cmd)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/accounts/share", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.shares.ListAccounts(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/accounts/share", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.shares.CreateAccount(r.Context(), u, cmd)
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
