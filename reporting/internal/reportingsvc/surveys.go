package reportingsvc

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/reporting/internal/store/postgres"
)

type SurveyData struct {
	ID          int64  `json:"id"`
	Key         string `json:"key"`
	Name        string `json:"name"`
	CountryCode string `json:"countryCode"`
	Description string `json:"description,omitempty"`
	ValidFrom   string `json:"validFrom"`
	ValidTo     string `json:"validTo"`
}

type ScorecardData struct {
	ID         int64  `json:"id"`
	SurveyID   int64  `json:"surveyId"`
	ClientID   int64  `json:"clientId"`
	UserID     int64  `json:"userId"`
	TotalScore string `json:"totalScore"`
	CreatedOn  string `json:"createdOn"`
}

// CalculateScorecardTotal sums exact decimal response values.
func CalculateScorecardTotal(values []string) (core.Decimal, error) {
	total := core.ZeroDecimal()
	for _, raw := range values {
		d, err := core.ParseDecimal(raw)
		if err != nil {
			return core.Decimal{}, &core.PlatformApiDataValidationException{
				Errors: []core.ApiParameterError{
					core.ParameterError("validation.msg.scorecard.value.invalid", fmt.Sprintf("Invalid score value %q.", raw), "value"),
				},
			}
		}
		total = total.Add(d)
	}
	return total, nil
}

type SurveyService struct {
	store *postgres.Store
}

func NewSurveyService(store *postgres.Store) *SurveyService {
	return &SurveyService{store: store}
}

func (s *SurveyService) ListSurveys(ctx context.Context, user *security.AuthenticatedUser) ([]SurveyData, error) {
	if err := user.ValidateHasReadPermission("SURVEY"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListSurveys(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]SurveyData, 0, len(rows))
	for _, r := range rows {
		out = append(out, SurveyData{
			ID: r.ID, Key: r.Key, Name: r.Name, CountryCode: r.CountryCode,
			Description: r.Description.String,
			ValidFrom:   r.ValidFrom.Time.UTC().Format(time.RFC3339),
			ValidTo:     r.ValidTo.Time.UTC().Format(time.RFC3339),
		})
	}
	return out, nil
}

func (s *SurveyService) CreateSurvey(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("SURVEY"); err != nil {
		return nil, err
	}
	key := strings.TrimSpace(cmd.ExtractString("key"))
	name := strings.TrimSpace(cmd.ExtractString("name"))
	country := strings.ToUpper(strings.TrimSpace(cmd.ExtractString("countryCode")))
	if key == "" || name == "" || country == "" {
		return nil, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.survey.required", "key, name, and countryCode are required.", "key"),
			},
		}
	}
	now := time.Now().UTC()
	id, err := s.store.Query.CreateSurvey(ctx, postgres.CreateSurveyParams{
		Key: key, Name: name, CountryCode: country,
		Description: postgres.Text(cmd.ExtractString("description")),
		ValidFrom:   postgres.Timestamptz(now),
		ValidTo:     postgres.Timestamptz(now.AddDate(10, 0, 0)),
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.survey.duplicate.key",
				DefaultUserMessage:       "Survey key already exists.",
			}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *SurveyService) ListScorecards(ctx context.Context, user *security.AuthenticatedUser, surveyID int64) ([]ScorecardData, error) {
	if err := user.ValidateHasReadPermission("SURVEY"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListScorecardsBySurvey(ctx, surveyID)
	if err != nil {
		return nil, err
	}
	out := make([]ScorecardData, 0, len(rows))
	for _, r := range rows {
		out = append(out, ScorecardData{
			ID: r.ID, SurveyID: r.SurveyID, ClientID: r.ClientID, UserID: r.UserID,
			TotalScore: r.TotalScore, CreatedOn: r.CreatedOn.Time.UTC().Format(time.RFC3339),
		})
	}
	return out, nil
}

func (s *SurveyService) CreateScorecard(ctx context.Context, user *security.AuthenticatedUser, surveyID, clientID int64, values []string) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("SURVEY"); err != nil {
		return nil, err
	}
	total, err := CalculateScorecardTotal(values)
	if err != nil {
		return nil, err
	}
	id, err := s.store.Query.CreateScorecard(ctx, postgres.CreateScorecardParams{
		SurveyID:   surveyID,
		ClientID:   clientID,
		UserID:     user.Data.UserID,
		TotalScore: total.StringFixed(6),
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id, ClientID: &clientID}, nil
}
