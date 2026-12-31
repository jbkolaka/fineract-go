package reportingsvc

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"regexp"
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5"
	"github.com/jbkolaka/fineract-go/reporting/internal/store/postgres"
)

var (
	sqlCommentRe   = regexp.MustCompile(`(--|/\*|\*/)`)
	sqlForbiddenRe = regexp.MustCompile(`(?i)\b(INSERT|UPDATE|DELETE|DROP|ALTER|CREATE|TRUNCATE|GRANT|REVOKE|COPY|EXECUTE|CALL|VACUUM|SET)\b`)
)

// ValidateSafeReportQuery enforces strict read-only single-statement SELECT validation.
// Note: production deployments must ALSO execute report SQL under a read-only PostgreSQL role with statement_timeout.
func ValidateSafeReportQuery(raw string) error {
	q := strings.TrimSpace(raw)
	if q == "" {
		return &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.report.sql.empty", "Report SQL cannot be empty.", "reportSql"),
			},
		}
	}
	trimmed := strings.TrimSuffix(q, ";")
	if strings.Contains(trimmed, ";") {
		return &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.report.sql.multiple.statements", "Multiple SQL statements are not allowed.", "reportSql"),
			},
		}
	}
	if sqlCommentRe.MatchString(trimmed) {
		return &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.report.sql.comments.forbidden", "SQL comments are not allowed in report queries.", "reportSql"),
			},
		}
	}
	upper := strings.ToUpper(strings.TrimSpace(trimmed))
	if !strings.HasPrefix(upper, "SELECT ") && !strings.HasPrefix(upper, "WITH ") {
		return &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.report.sql.must.be.select", "Only SELECT/WITH read-only queries are allowed.", "reportSql"),
			},
		}
	}
	if sqlForbiddenRe.MatchString(trimmed) {
		return &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.report.sql.forbidden.keyword", "Forbidden mutating or DDL SQL keyword detected.", "reportSql"),
			},
		}
	}
	return nil
}

// FormatCSV serializes tabular report columns and rows into RFC 4180 CSV.
func FormatCSV(headers []string, rows [][]string) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(headers); err != nil {
		return nil, err
	}
	for _, row := range rows {
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

type ReportData struct {
	ID             int64  `json:"id"`
	ReportName     string `json:"reportName"`
	ReportType     string `json:"reportType"`
	ReportSubType  string `json:"reportSubType,omitempty"`
	ReportCategory string `json:"reportCategory,omitempty"`
	ReportSQL      string `json:"reportSql,omitempty"`
	Description    string `json:"description,omitempty"`
	CoreReport     bool   `json:"coreReport"`
	UseReport      bool   `json:"useReport"`
}

type ReportService struct {
	store *postgres.Store
}

func NewReportService(store *postgres.Store) *ReportService {
	return &ReportService{store: store}
}

func (s *ReportService) ListReports(ctx context.Context, user *security.AuthenticatedUser) ([]ReportData, error) {
	if err := user.ValidateHasReadPermission("REPORT"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListReports(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ReportData, 0, len(rows))
	for _, r := range rows {
		out = append(out, ReportData{
			ID:             r.ID,
			ReportName:     r.ReportName,
			ReportType:     r.ReportType,
			ReportSubType:  r.ReportSubtype.String,
			ReportCategory: r.ReportCategory.String,
			Description:    r.Description.String,
			CoreReport:     r.CoreReport,
			UseReport:      r.UseReport,
		})
	}
	return out, nil
}

func (s *ReportService) GetReport(ctx context.Context, user *security.AuthenticatedUser, id int64) (*ReportData, error) {
	if err := user.ValidateHasReadPermission("REPORT"); err != nil {
		return nil, err
	}
	r, err := s.store.Query.GetReportByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.report.id.invalid",
				DefaultUserMessage:       "Report not found.",
			}
		}
		return nil, err
	}
	return &ReportData{
		ID:             r.ID,
		ReportName:     r.ReportName,
		ReportType:     r.ReportType,
		ReportSubType:  r.ReportSubtype.String,
		ReportCategory: r.ReportCategory.String,
		ReportSQL:      r.ReportSql.String,
		Description:    r.Description.String,
		CoreReport:     r.CoreReport,
		UseReport:      r.UseReport,
	}, nil
}

func (s *ReportService) CreateReport(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("REPORT"); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(cmd.ExtractString("reportName"))
	rtype := strings.TrimSpace(cmd.ExtractString("reportType"))
	sqlText := strings.TrimSpace(cmd.ExtractString("reportSql"))
	if name == "" || rtype == "" {
		return nil, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.report.required", "reportName and reportType are required.", "reportName"),
			},
		}
	}
	if sqlText != "" {
		if err := ValidateSafeReportQuery(sqlText); err != nil {
			return nil, err
		}
	}
	useReport := true
	if cmd.HasParameter("useReport") {
		useReport = cmd.BooleanPrimitiveValueOfParameterNamed("useReport")
	}
	id, err := s.store.Query.CreateReport(ctx, postgres.CreateReportParams{
		ReportName:     name,
		ReportType:     rtype,
		ReportSubtype:  postgres.Text(cmd.ExtractString("reportSubType")),
		ReportCategory: postgres.Text(cmd.ExtractString("reportCategory")),
		ReportSql:      postgres.Text(sqlText),
		Description:    postgres.Text(cmd.ExtractString("description")),
		UseReport:      useReport,
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.report.duplicate.name",
				DefaultUserMessage:       "Report name already exists.",
			}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *ReportService) DeleteReport(ctx context.Context, user *security.AuthenticatedUser, id int64) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasDeletePermission("REPORT"); err != nil {
		return nil, err
	}
	if err := s.store.Query.DeleteReport(ctx, id); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *ReportService) ListDatatables(ctx context.Context, user *security.AuthenticatedUser) ([]map[string]any, error) {
	if err := user.ValidateHasReadPermission("DATATABLE"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListDatatables(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{
			"registeredTableName":  r.RegisteredTableName,
			"applicationTableName": r.ApplicationTableName,
			"entitySubType":        r.EntitySubtype.String,
			"category":             r.Category,
		})
	}
	return out, nil
}
