package batchcobsvc

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/batch-cob/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5"
)

type JobData struct {
	ID                 int64  `json:"jobId"`
	Name               string `json:"name"`
	DisplayName        string `json:"displayName"`
	CronExpression     string `json:"cronExpression"`
	Active             bool   `json:"active"`
	CurrentlyRunning   bool   `json:"currentlyRunning"`
	LastRunTime        string `json:"lastRunStartTime,omitempty"`
	NextRunTime        string `json:"nextRunTime,omitempty"`
	InitializingError  string `json:"initializingError,omitempty"`
}

type JobRunHistoryData struct {
	ID           int64  `json:"id"`
	JobID        int64  `json:"jobId"`
	Version      int64  `json:"version"`
	StartTime    string `json:"jobRunStartTime"`
	EndTime      string `json:"jobRunEndTime,omitempty"`
	Status       string `json:"status"`
	ErrorMessage string `json:"jobRunErrorMessage,omitempty"`
	TriggerType  string `json:"triggerType"`
}

type JobService struct {
	store *postgres.Store
}

func NewJobService(store *postgres.Store) *JobService {
	return &JobService{store: store}
}

func (s *JobService) ListJobs(ctx context.Context, user *security.AuthenticatedUser) ([]JobData, error) {
	if err := user.ValidateHasReadPermission("SCHEDULER"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListJobs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]JobData, 0, len(rows))
	for _, r := range rows {
		out = append(out, JobData{
			ID:                r.ID,
			Name:              r.Name,
			DisplayName:       r.DisplayName,
			CronExpression:    r.CronExpression,
			Active:            r.IsActive,
			CurrentlyRunning:  r.IsCurrentlyRunning,
			LastRunTime:       formatOptTime(r.LastRunTime),
			NextRunTime:       formatOptTime(r.NextRunTime),
			InitializingError: r.InitializingErrorlog.String,
		})
	}
	return out, nil
}

func (s *JobService) CreateJob(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("UPDATE_SCHEDULER"); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(cmd.ExtractString("name"))
	display := strings.TrimSpace(cmd.ExtractString("displayName"))
	cron := strings.TrimSpace(cmd.ExtractString("cronExpression"))
	if name == "" || display == "" || cron == "" {
		return nil, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.job.required", "name, displayName, and cronExpression are required.", "name"),
			},
		}
	}
	id, err := s.store.Query.CreateJob(ctx, postgres.CreateJobParams{
		Name:           name,
		DisplayName:    display,
		CronExpression: cron,
		IsActive:       true,
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.job.duplicate.name",
				DefaultUserMessage:       "Job name already exists.",
			}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *JobService) ExecuteJob(ctx context.Context, user *security.AuthenticatedUser, jobID int64) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("UPDATE_SCHEDULER"); err != nil {
		return nil, err
	}
	job, err := s.store.Query.GetJobByID(ctx, jobID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.job.id.invalid",
				DefaultUserMessage:       "Scheduler job not found.",
			}
		}
		return nil, err
	}
	if job.IsCurrentlyRunning {
		return nil, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.job.already.running",
			DefaultUserMessage:       "Scheduler job is already running.",
		}
	}
	if err := s.store.Query.UpdateJobRunning(ctx, postgres.UpdateJobRunningParams{ID: jobID, IsCurrentlyRunning: true}); err != nil {
		return nil, err
	}
	defer func() {
		_ = s.store.Query.UpdateJobRunning(ctx, postgres.UpdateJobRunningParams{ID: jobID, IsCurrentlyRunning: false})
	}()
	runID, err := s.store.Query.CreateJobRunHistory(ctx, postgres.CreateJobRunHistoryParams{
		JobID:       jobID,
		Status:      "SUCCESS",
		TriggerType: "MANUAL",
	})
	if err != nil {
		return nil, err
	}
	if err := s.store.Query.CompleteJobRunHistory(ctx, postgres.CompleteJobRunHistoryParams{
		ID:     runID,
		Status: "SUCCESS",
	}); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &runID}, nil
}

func (s *JobService) ListJobHistory(ctx context.Context, user *security.AuthenticatedUser, jobID int64, limit, offset int32) ([]JobRunHistoryData, error) {
	if err := user.ValidateHasReadPermission("SCHEDULER"); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.store.Query.ListJobRunHistory(ctx, postgres.ListJobRunHistoryParams{
		JobID:  jobID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	out := make([]JobRunHistoryData, 0, len(rows))
	for _, r := range rows {
		out = append(out, JobRunHistoryData{
			ID:           r.ID,
			JobID:        r.JobID,
			Version:      r.Version,
			StartTime:    r.StartTime.Time.UTC().Format(time.RFC3339),
			EndTime:      formatOptTime(r.EndTime),
			Status:       r.Status,
			ErrorMessage: r.ErrorMessage.String,
			TriggerType:  r.TriggerType,
		})
	}
	return out, nil
}
