package reportingsvc

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"text/template"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5"
	"github.com/jbkolaka/fineract-go/reporting/internal/store/postgres"
)

type AdHocData struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Query       string `json:"query"`
	TableName   string `json:"tableName"`
	TableFields string `json:"tableFields"`
	Email       string `json:"email,omitempty"`
	Active      bool   `json:"isActive"`
}

type TemplateData struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Text   string `json:"text"`
	Entity int32  `json:"entity"`
	Type   int32  `json:"type"`
}

// RenderTemplate safely executes a Go text/template with no custom functions and missingkey=error.
func RenderTemplate(tmplText string, data map[string]any) (string, error) {
	t, err := template.New("fineract").Option("missingkey=error").Parse(tmplText)
	if err != nil {
		return "", &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.template.syntax.invalid", err.Error(), "text"),
			},
		}
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.template.render.failed", err.Error(), "text"),
			},
		}
	}
	return buf.String(), nil
}

type AdHocAndTemplateService struct {
	store *postgres.Store
}

func NewAdHocAndTemplateService(store *postgres.Store) *AdHocAndTemplateService {
	return &AdHocAndTemplateService{store: store}
}

func (s *AdHocAndTemplateService) ListAdHoc(ctx context.Context, user *security.AuthenticatedUser) ([]AdHocData, error) {
	if err := user.ValidateHasReadPermission("ADHOC"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListAdHocQueries(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]AdHocData, 0, len(rows))
	for _, r := range rows {
		out = append(out, AdHocData{
			ID: r.ID, Name: r.Name, Query: r.Query, TableName: r.TableName,
			TableFields: r.TableFields, Email: r.Email.String, Active: r.IsActive,
		})
	}
	return out, nil
}

func (s *AdHocAndTemplateService) CreateAdHoc(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("ADHOC"); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(cmd.ExtractString("name"))
	query := strings.TrimSpace(cmd.ExtractString("query"))
	tableName := strings.TrimSpace(cmd.ExtractString("tableName"))
	tableFields := strings.TrimSpace(cmd.ExtractString("tableFields"))
	if name == "" || query == "" || tableName == "" || tableFields == "" {
		return nil, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.adhoc.required", "name, query, tableName, and tableFields are required.", "name"),
			},
		}
	}
	if err := ValidateSafeReportQuery(query); err != nil {
		return nil, err
	}
	id, err := s.store.Query.CreateAdHocQuery(ctx, postgres.CreateAdHocQueryParams{
		Name: name, Query: query, TableName: tableName, TableFields: tableFields,
		Email: postgres.Text(cmd.ExtractString("email")), IsActive: true,
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.adhoc.duplicate.name",
				DefaultUserMessage:       "Ad-hoc query name already exists.",
			}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *AdHocAndTemplateService) ListTemplates(ctx context.Context, user *security.AuthenticatedUser) ([]TemplateData, error) {
	if err := user.ValidateHasReadPermission("TEMPLATE"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListTemplates(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]TemplateData, 0, len(rows))
	for _, r := range rows {
		out = append(out, TemplateData{ID: r.ID, Name: r.Name, Text: r.Text, Entity: r.Entity, Type: r.Type})
	}
	return out, nil
}

func (s *AdHocAndTemplateService) CreateTemplate(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("TEMPLATE"); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(cmd.ExtractString("name"))
	text := cmd.ExtractString("text")
	if name == "" || strings.TrimSpace(text) == "" {
		return nil, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.template.required", "name and text are required.", "name"),
			},
		}
	}
	entity := int32(0)
	if e := cmd.ExtractIntegerSansLocale("entity"); e != nil {
		entity = int32(*e)
	}
	ttype := int32(0)
	if tp := cmd.ExtractIntegerSansLocale("type"); tp != nil {
		ttype = int32(*tp)
	}
	id, err := s.store.Query.CreateTemplate(ctx, postgres.CreateTemplateParams{
		Name: name, Text: text, Entity: entity, Type: ttype,
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.template.duplicate.name",
				DefaultUserMessage:       "Template name already exists.",
			}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *AdHocAndTemplateService) RenderTemplateByID(ctx context.Context, user *security.AuthenticatedUser, id int64, data map[string]any) (string, error) {
	if err := user.ValidateHasReadPermission("TEMPLATE"); err != nil {
		return "", err
	}
	r, err := s.store.Query.GetTemplateByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.template.id.invalid",
				DefaultUserMessage:       "Template not found.",
			}
		}
		return "", err
	}
	return RenderTemplate(r.Text, data)
}
