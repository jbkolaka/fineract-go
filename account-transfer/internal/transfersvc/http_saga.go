package transfersvc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/httpkit"
)

// HTTPSagaExecutor dispatches account transfer debit/credit legs and compensations
// over HTTP to savings-shares and loan microservices using idempotency keys.
type HTTPSagaExecutor struct {
	SavingsBaseURL string
	LoanBaseURL    string
	Client         *http.Client
	AuthHeader     func(ctx context.Context) string
}

func NewHTTPSagaExecutor(savingsURL, loanURL string, client *http.Client) *HTTPSagaExecutor {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &HTTPSagaExecutor{
		SavingsBaseURL: strings.TrimRight(strings.TrimSpace(savingsURL), "/"),
		LoanBaseURL:    strings.TrimRight(strings.TrimSpace(loanURL), "/"),
		Client:         client,
	}
}

func (e *HTTPSagaExecutor) ExecuteDebitLeg(ctx context.Context, req TransferSagaRequest) error {
	if req.FromSavingsAccountID != nil && *req.FromSavingsAccountID > 0 {
		url := fmt.Sprintf("%s/v1/savingsaccounts/%d/transactions?command=withdrawal", e.SavingsBaseURL, *req.FromSavingsAccountID)
		return e.post(ctx, url, req.IdempotencyKey+":debit", map[string]any{
			"transactionAmount": req.Amount.StringFixed(6),
			"currencyCode":      req.CurrencyCode,
			"externalId":        fmt.Sprintf("transfer-%d-debit", req.TransferID),
		})
	}
	if req.FromLoanAccountID != nil && *req.FromLoanAccountID > 0 {
		url := fmt.Sprintf("%s/v1/loans/%d/transactions?command=disburse", e.LoanBaseURL, *req.FromLoanAccountID)
		return e.post(ctx, url, req.IdempotencyKey+":debit", map[string]any{
			"transactionAmount": req.Amount.StringFixed(6),
			"externalId":        fmt.Sprintf("transfer-%d-debit", req.TransferID),
		})
	}
	return &core.PlatformApiDataValidationException{
		Errors: []core.ApiParameterError{core.ParameterError("validation.msg.saga.source.missing", "No debit leg account specified.", "fromAccountId")},
	}
}

func (e *HTTPSagaExecutor) ExecuteCreditLeg(ctx context.Context, req TransferSagaRequest) error {
	if req.ToSavingsAccountID != nil && *req.ToSavingsAccountID > 0 {
		url := fmt.Sprintf("%s/v1/savingsaccounts/%d/transactions?command=deposit", e.SavingsBaseURL, *req.ToSavingsAccountID)
		return e.post(ctx, url, req.IdempotencyKey+":credit", map[string]any{
			"transactionAmount": req.Amount.StringFixed(6),
			"currencyCode":      req.CurrencyCode,
			"externalId":        fmt.Sprintf("transfer-%d-credit", req.TransferID),
		})
	}
	if req.ToLoanAccountID != nil && *req.ToLoanAccountID > 0 {
		url := fmt.Sprintf("%s/v1/loans/%d/transactions?command=repayment", e.LoanBaseURL, *req.ToLoanAccountID)
		return e.post(ctx, url, req.IdempotencyKey+":credit", map[string]any{
			"transactionAmount": req.Amount.StringFixed(6),
			"externalId":        fmt.Sprintf("transfer-%d-credit", req.TransferID),
		})
	}
	return &core.PlatformApiDataValidationException{
		Errors: []core.ApiParameterError{core.ParameterError("validation.msg.saga.dest.missing", "No credit leg account specified.", "toAccountId")},
	}
}

func (e *HTTPSagaExecutor) CompensateDebitLeg(ctx context.Context, req TransferSagaRequest) error {
	if req.FromSavingsAccountID != nil && *req.FromSavingsAccountID > 0 {
		url := fmt.Sprintf("%s/v1/savingsaccounts/%d/transactions?command=deposit", e.SavingsBaseURL, *req.FromSavingsAccountID)
		return e.post(ctx, url, req.IdempotencyKey+":compensate", map[string]any{
			"transactionAmount": req.Amount.StringFixed(6),
			"currencyCode":      req.CurrencyCode,
			"externalId":        fmt.Sprintf("transfer-%d-compensate", req.TransferID),
		})
	}
	return nil
}

func (e *HTTPSagaExecutor) post(ctx context.Context, url, idemKey string, body map[string]any) error {
	if strings.HasPrefix(url, "/v1/") {
		return &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.saga.target.unconfigured",
			DefaultUserMessage:       "Target service URL is not configured for saga execution.",
		}
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set(httpkit.HeaderTenantID, core.TenantIDFromContext(ctx))
	if reqID := core.RequestIDFromContext(ctx); reqID != "" {
		httpReq.Header.Set(httpkit.HeaderRequestID, reqID)
	}
	if idemKey != "" {
		httpReq.Header.Set(httpkit.HeaderIdempotencyKey, idemKey)
	}
	if e.AuthHeader != nil {
		if auth := e.AuthHeader(ctx); auth != "" {
			httpReq.Header.Set("Authorization", auth)
		}
	}
	resp, err := e.Client.Do(httpReq)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.saga.leg.failed",
			DefaultUserMessage:       fmt.Sprintf("Downstream transfer leg returned HTTP %d.", resp.StatusCode),
		}
	}
	return nil
}
