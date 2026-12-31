package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/charges-pricing/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

// TaxComponentData mirrors org.apache.fineract.portfolio.tax.data.TaxComponentData.
type TaxComponentData struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Percentage string `json:"percentage"`
	StartDate  string `json:"startDate"`
}

// TaxGroupData mirrors org.apache.fineract.portfolio.tax.data.TaxGroupData.
type TaxGroupData struct {
	ID           int64            `json:"id"`
	Name         string           `json:"name"`
	TaxAssocs    []TaxAssocData   `json:"taxAssociations,omitempty"`
}

type TaxAssocData struct {
	ID            int64  `json:"id"`
	ComponentID   int64  `json:"taxComponentId"`
	ComponentName string `json:"taxComponentName"`
	Percentage    string `json:"percentage"`
	StartDate     string `json:"startDate"`
}

// CalculateTaxSplit computes exact tax component amounts for a base amount.
func CalculateTaxSplit(base core.Decimal, percentages []core.Decimal, scale int) ([]core.Decimal, core.Decimal, error) {
	hundred := core.DecimalFromInt64(100)
	parts := make([]core.Decimal, 0, len(percentages))
	total := core.ZeroDecimal()
	for _, p := range percentages {
		rate, err := p.Div(hundred)
		if err != nil {
			return nil, core.Decimal{}, err
		}
		amt := base.Mul(rate).Round(scale, core.RoundingHalfEven)
		parts = append(parts, amt)
		total = total.Add(amt)
	}
	return parts, total.Round(scale, core.RoundingHalfEven), nil
}

type TaxService struct {
	store *postgres.Store
}

func NewTaxService(store *postgres.Store) *TaxService {
	return &TaxService{store: store}
}

func (s *TaxService) ListComponents(ctx context.Context, user *security.AuthenticatedUser) ([]TaxComponentData, error) {
	if err := user.ValidateHasReadPermission("TAXCOMPONENT"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListTaxComponents(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]TaxComponentData, 0, len(rows))
	for _, r := range rows {
		out = append(out, TaxComponentData{
			ID: r.ID, Name: r.Name, Percentage: r.Percentage,
			StartDate: r.StartDate.Time.Format("2006-01-02"),
		})
	}
	return out, nil
}

func (s *TaxService) CreateComponent(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("TAXCOMPONENT"); err != nil {
		return nil, err
	}
	name := cmd.ExtractString("name")
	pctRaw := strings.TrimSpace(fmt.Sprintf("%v", cmd.Value["percentage"]))
	if name == "" || cmd.Value["percentage"] == nil {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.taxcomponent.required", "name and percentage are required.", "percentage"),
		}}
	}
	pct, err := core.ParseDecimal(pctRaw)
	if err != nil || pct.IsNegative() {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.taxcomponent.percentage.invalid", "percentage must be a non-negative decimal.", "percentage"),
		}}
	}
	startDate := time.Now().UTC()
	if sd, err := cmd.LocalDate("startDate"); err != nil {
		return nil, err
	} else if sd != nil {
		startDate = *sd
	}
	id, err := s.store.Query.CreateTaxComponent(ctx, postgres.CreateTaxComponentParams{
		Name:       name,
		Percentage: pct.StringFixed(6),
		StartDate:  postgres.Date(startDate),
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{GlobalisationMessageCode: "error.msg.taxcomponent.duplicate", DefaultUserMessage: "Tax component name already exists."}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *TaxService) ListGroups(ctx context.Context, user *security.AuthenticatedUser) ([]TaxGroupData, error) {
	if err := user.ValidateHasReadPermission("TAXGROUP"); err != nil {
		return nil, err
	}
	groups, err := s.store.Query.ListTaxGroups(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]TaxGroupData, 0, len(groups))
	for _, g := range groups {
		gd := TaxGroupData{ID: g.ID, Name: g.Name}
		if maps, err := s.store.Query.ListTaxGroupMappings(ctx, g.ID); err == nil {
			for _, m := range maps {
				gd.TaxAssocs = append(gd.TaxAssocs, TaxAssocData{
					ID: m.ID, ComponentID: m.TaxComponentID, ComponentName: m.ComponentName,
					Percentage: m.Percentage, StartDate: m.StartDate.Time.Format("2006-01-02"),
				})
			}
		}
		out = append(out, gd)
	}
	return out, nil
}

func (s *TaxService) CreateGroup(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("TAXGROUP"); err != nil {
		return nil, err
	}
	name := cmd.ExtractString("name")
	if name == "" {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.taxgroup.name.required", "name is required.", "name"),
		}}
	}
	var id int64
	err := s.store.WithTx(ctx, func(q *postgres.Queries) error {
		gid, err := q.CreateTaxGroup(ctx, name)
		if err != nil {
			return err
		}
		id = gid
		if raw, ok := cmd.Value["taxComponents"].([]any); ok {
			for _, item := range raw {
				m, ok := item.(map[string]any)
				if !ok {
					continue
				}
				cidF, ok := m["taxComponentId"].(float64)
				if !ok {
					continue
				}
				if err := q.AddTaxGroupMapping(ctx, postgres.AddTaxGroupMappingParams{
					TaxGroupID:     gid,
					TaxComponentID: int64(cidF),
					StartDate:      postgres.Date(time.Now().UTC()),
				}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{GlobalisationMessageCode: "error.msg.taxgroup.duplicate", DefaultUserMessage: "Tax group name already exists."}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}
