package httpapi

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/jbkolaka/fineract-go/charges-pricing/internal/config"
	chargesvc "github.com/jbkolaka/fineract-go/charges-pricing/internal/portfolio/charge/service"
	ratesvc "github.com/jbkolaka/fineract-go/charges-pricing/internal/portfolio/rate/service"
	taxsvc "github.com/jbkolaka/fineract-go/charges-pricing/internal/portfolio/tax/service"
	"github.com/jbkolaka/fineract-go/charges-pricing/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/httpkit"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

type Server struct {
	store    *postgres.Store
	charges  *chargesvc.ChargeService
	taxes    *taxsvc.TaxService
	pricing  *ratesvc.PricingService
	security *security.PlatformSecurityContext
}

func New(cfg config.Config, store *postgres.Store) *Server {
	return &Server{
		store:    store,
		charges:  chargesvc.NewChargeService(store),
		taxes:    taxsvc.NewTaxService(store),
		pricing:  ratesvc.NewPricingService(store),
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

	// Charges
	mux.HandleFunc("GET /v1/charges", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.charges.ListCharges(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/charges", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.charges.CreateCharge(r.Context(), u, cmd)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/charges/{chargeId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("chargeId"), "chargeId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.charges.GetCharge(r.Context(), u, id)
		respond(w, res, err)
	}))
	mux.HandleFunc("DELETE /v1/charges/{chargeId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("chargeId"), "chargeId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.charges.DeleteCharge(r.Context(), u, id)
		respond(w, res, err)
	}))

	// Taxes
	mux.HandleFunc("GET /v1/taxes/component", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.taxes.ListComponents(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/taxes/component", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.taxes.CreateComponent(r.Context(), u, cmd)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/taxes/group", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.taxes.ListGroups(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/taxes/group", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.taxes.CreateGroup(r.Context(), u, cmd)
		respond(w, res, err)
	}))

	// Rates & Floating Rates
	mux.HandleFunc("GET /v1/rates", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.pricing.ListRates(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/rates", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.pricing.CreateRate(r.Context(), u, cmd)
		respond(w, res, err)
	}))
	mux.HandleFunc("GET /v1/floatingrates", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.pricing.ListFloatingRates(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/floatingrates", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.pricing.CreateFloatingRate(r.Context(), u, cmd)
		respond(w, res, err)
	}))

	// Payment Types
	mux.HandleFunc("GET /v1/paymenttypes", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		res, err := s.pricing.ListPaymentTypes(r.Context(), u)
		respond(w, res, err)
	}))
	mux.HandleFunc("POST /v1/paymenttypes", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		cmd, err := readCmd(r)
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.pricing.CreatePaymentType(r.Context(), u, cmd)
		respond(w, res, err)
	}))
	mux.HandleFunc("DELETE /v1/paymenttypes/{paymentTypeId}", s.withAuth(func(w http.ResponseWriter, r *http.Request, u *security.AuthenticatedUser) {
		id, err := httpkit.ParseInt64Param(r.PathValue("paymentTypeId"), "paymentTypeId")
		if err != nil {
			httpkit.WriteError(w, err)
			return
		}
		res, err := s.pricing.DeletePaymentType(r.Context(), u, int32(id))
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
