package service

import (
	"context"
	"errors"
	"time"

	"github.com/jbkolaka/fineract-go/accounting/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type TrialBalanceLine struct {
	GLAccountID    int64  `json:"glAccountId"`
	GLCode         string `json:"glCode"`
	GLAccountName  string `json:"glAccountName"`
	Classification int16  `json:"classification"`
	CurrencyCode   string `json:"currencyCode"`
	TotalDebits    string `json:"totalDebits"`
	TotalCredits   string `json:"totalCredits"`
	NetBalance     string `json:"netBalance"`
}

type TrialBalanceReport struct {
	Lines        []TrialBalanceLine `json:"lines"`
	TotalDebits  string             `json:"totalDebits"`
	TotalCredits string             `json:"totalCredits"`
	Balanced     bool               `json:"balanced"`
}

// ComputeTrialBalance aggregates debits/credits using exact decimal math and verifies balance.
func ComputeTrialBalance(lines []TrialBalanceLine) (TrialBalanceReport, error) {
	sumDr := core.ZeroDecimal()
	sumCr := core.ZeroDecimal()
	out := make([]TrialBalanceLine, 0, len(lines))
	for _, ln := range lines {
		dr, err := core.ParseDecimal(ln.TotalDebits)
		if err != nil {
			return TrialBalanceReport{}, err
		}
		cr, err := core.ParseDecimal(ln.TotalCredits)
		if err != nil {
			return TrialBalanceReport{}, err
		}
		ln.TotalDebits = dr.StringFixed(6)
		ln.TotalCredits = cr.StringFixed(6)
		ln.NetBalance = dr.Sub(cr).StringFixed(6)
		sumDr = sumDr.Add(dr)
		sumCr = sumCr.Add(cr)
		out = append(out, ln)
	}
	return TrialBalanceReport{
		Lines:        out,
		TotalDebits:  sumDr.StringFixed(6),
		TotalCredits: sumCr.StringFixed(6),
		Balanced:     sumDr.Equal(sumCr),
	}, nil
}

type ProvisioningEntryData struct {
	ID                  int64  `json:"id"`
	JournalEntryCreated bool   `json:"journalEntryCreated"`
	ProvisioningDate    string `json:"createdDate"`
}

type ProvisioningService struct {
	store *postgres.Store
}

func NewProvisioningService(store *postgres.Store) *ProvisioningService {
	return &ProvisioningService{store: store}
}

func (s *ProvisioningService) TrialBalance(ctx context.Context, user *security.AuthenticatedUser, officeID *int64, fromDate, toDate *time.Time) (TrialBalanceReport, error) {
	if err := user.ValidateHasReadPermission("JOURNALENTRY"); err != nil {
		return TrialBalanceReport{}, err
	}
	params := postgres.GetTrialBalanceRowsParams{}
	if officeID != nil {
		params.OfficeID = pgtype.Int8{Int64: *officeID, Valid: true}
	}
	if fromDate != nil {
		params.FromDate = pgtype.Date{Time: fromDate.UTC(), Valid: true}
	}
	if toDate != nil {
		params.ToDate = pgtype.Date{Time: toDate.UTC(), Valid: true}
	}
	rows, err := s.store.Query.GetTrialBalanceRows(ctx, params)
	if err != nil {
		return TrialBalanceReport{}, err
	}
	lines := make([]TrialBalanceLine, 0, len(rows))
	for _, r := range rows {
		lines = append(lines, TrialBalanceLine{
			GLAccountID: r.GlAccountID, GLCode: r.GlCode, GLAccountName: r.GlAccountName,
			Classification: r.ClassificationEnum, CurrencyCode: r.CurrencyCode,
			TotalDebits: r.TotalDebits, TotalCredits: r.TotalCredits,
		})
	}
	return ComputeTrialBalance(lines)
}

func (s *ProvisioningService) ListEntries(ctx context.Context, user *security.AuthenticatedUser) ([]ProvisioningEntryData, error) {
	if err := user.ValidateHasReadPermission("PROVISIONINGENTRIES"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListProvisioningEntries(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ProvisioningEntryData, 0, len(rows))
	for _, r := range rows {
		out = append(out, ProvisioningEntryData{
			ID: r.ID, JournalEntryCreated: r.JournalEntryCreated,
			ProvisioningDate: r.ProvisioningDate.Time.Format("2006-01-02"),
		})
	}
	return out, nil
}

func (s *ProvisioningService) GetEntry(ctx context.Context, user *security.AuthenticatedUser, id int64) (*ProvisioningEntryData, error) {
	if err := user.ValidateHasReadPermission("PROVISIONINGENTRIES"); err != nil {
		return nil, err
	}
	r, err := s.store.Query.GetProvisioningEntryByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{GlobalisationMessageCode: "error.msg.provisioningentry.id.invalid", DefaultUserMessage: "Provisioning entry not found."}
		}
		return nil, err
	}
	return &ProvisioningEntryData{
		ID: r.ID, JournalEntryCreated: r.JournalEntryCreated,
		ProvisioningDate: r.ProvisioningDate.Time.Format("2006-01-02"),
	}, nil
}

func (s *ProvisioningService) CreateEntry(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("PROVISIONINGENTRIES"); err != nil {
		return nil, err
	}
	date := time.Now().UTC()
	if d, err := cmd.LocalDate("date"); err != nil {
		return nil, err
	} else if d != nil {
		date = *d
	}
	id, err := s.store.Query.CreateProvisioningEntry(ctx, postgres.CreateProvisioningEntryParams{
		JournalEntryCreated: cmd.BooleanPrimitiveValueOfParameterNamed("createjournalentries"),
		ProvisioningDate:    pgtype.Date{Time: date, Valid: true},
		CreatedbyID:         pgtype.Int8{Int64: user.Data.UserID, Valid: user.Data.UserID > 0},
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}
