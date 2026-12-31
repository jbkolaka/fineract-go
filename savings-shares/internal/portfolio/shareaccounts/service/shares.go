package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/savings-shares/internal/store/postgres"
)

type ShareProductData struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	ShortName    string `json:"shortName"`
	CurrencyCode string `json:"currencyCode"`
	TotalShares  int64  `json:"totalShares"`
	IssuedShares int64  `json:"issuedShares"`
	UnitPrice    string `json:"unitPrice"`
}

type ShareAccountData struct {
	ID             int64  `json:"id"`
	AccountNo      string `json:"accountNo"`
	ClientID       int64  `json:"clientId"`
	ProductID      int64  `json:"productId"`
	Status         int32  `json:"status"`
	ApprovedShares int64  `json:"totalApprovedShares"`
	PendingShares  int64  `json:"totalPendingShares"`
}

type ShareService struct {
	store *postgres.Store
}

func NewShareService(store *postgres.Store) *ShareService { return &ShareService{store: store} }

func (s *ShareService) ListProducts(ctx context.Context, user *security.AuthenticatedUser) ([]ShareProductData, error) {
	if err := user.ValidateHasReadPermission("SHAREPRODUCT"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListShareProducts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ShareProductData, 0, len(rows))
	for _, r := range rows {
		out = append(out, ShareProductData{
			ID: r.ID, Name: r.Name, ShortName: r.ShortName, CurrencyCode: r.CurrencyCode,
			TotalShares: r.TotalShares, IssuedShares: r.IssuedShares, UnitPrice: r.UnitPrice,
		})
	}
	return out, nil
}

func (s *ShareService) CreateProduct(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("SHAREPRODUCT"); err != nil {
		return nil, err
	}
	name := cmd.ExtractString("name")
	shortName := cmd.ExtractString("shortName")
	currency := strings.ToUpper(cmd.ExtractString("currencyCode"))
	unitPrice, err := core.ParseDecimal(strings.TrimSpace(fmt.Sprintf("%v", cmd.Value["unitPrice"])))
	if name == "" || shortName == "" || currency == "" || err != nil || !unitPrice.IsPositive() {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.shareproduct.required", "name, shortName, currencyCode, and positive unitPrice are required.", "unitPrice"),
		}}
	}
	var totalShares int64
	if ts := cmd.ExtractLong("totalShares"); ts != nil {
		totalShares = *ts
	}
	nominal := int64(1)
	if ns := cmd.ExtractLong("sharesIssued"); ns != nil && *ns > 0 {
		nominal = *ns
	}
	id, err := s.store.Query.CreateShareProduct(ctx, postgres.CreateShareProductParams{
		Name: name, ShortName: shortName, Description: postgres.Text(cmd.ExtractString("description")),
		CurrencyCode: currency, CurrencyDigits: 2, TotalShares: totalShares,
		UnitPrice: unitPrice.StringFixed(6), NominalClientShares: nominal,
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *ShareService) ListAccounts(ctx context.Context, user *security.AuthenticatedUser) ([]ShareAccountData, error) {
	if err := user.ValidateHasReadPermission("SHAREACCOUNT"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListShareAccounts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ShareAccountData, 0, len(rows))
	for _, r := range rows {
		out = append(out, ShareAccountData{
			ID: r.ID, AccountNo: r.AccountNo, ClientID: r.ClientID, ProductID: r.ProductID,
			Status: r.StatusEnum, ApprovedShares: r.TotalApprovedShares, PendingShares: r.TotalPendingShares,
		})
	}
	return out, nil
}

func (s *ShareService) CreateAccount(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("SHAREACCOUNT"); err != nil {
		return nil, err
	}
	clientID := cmd.ExtractLong("clientId")
	prodID := cmd.ExtractLong("productId")
	if clientID == nil || prodID == nil {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.shareaccount.required", "clientId and productId are required.", "productId"),
		}}
	}
	var pending int64
	if p := cmd.ExtractLong("requestedShares"); p != nil {
		pending = *p
	}
	officeID := user.Data.OfficeID
	if officeID <= 0 {
		officeID = 1
	}
	var id int64
	err := s.store.WithTx(ctx, func(q *postgres.Queries) error {
		aid, err := q.CreateShareAccount(ctx, postgres.CreateShareAccountParams{
			AccountNo:          fmt.Sprintf("TMP-%d", time.Now().UnixNano()),
			ExternalID:         postgres.Text(cmd.ExtractString("externalId")),
			ClientID:           *clientID,
			ProductID:          *prodID,
			OfficeID:           officeID,
			StatusEnum:         100,
			TotalPendingShares: pending,
			SubmittedDate:      postgres.Date(time.Now().UTC()),
		})
		if err != nil {
			return err
		}
		id = aid
		return q.UpdateShareAccountNo(ctx, postgres.UpdateShareAccountNoParams{
			ID: aid, AccountNo: core.FormatAccountNumber(aid, "SH"),
		})
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id, ClientID: clientID}, nil
}
