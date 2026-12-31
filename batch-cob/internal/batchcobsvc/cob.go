package batchcobsvc

import (
	"context"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/batch-cob/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5/pgtype"
)

type COBPartition struct {
	PartitionNumber int     `json:"partitionNumber"`
	MinAccountID    int64   `json:"minLoanId"`
	MaxAccountID    int64   `json:"maxLoanId"`
	AccountIDs      []int64 `json:"loanIds"`
}

// BuildPartitions splits account IDs into deterministic bounded partitions for distributed COB workers.
func BuildPartitions(ids []int64, partitionSize int) []COBPartition {
	if len(ids) == 0 {
		return []COBPartition{}
	}
	if partitionSize <= 0 {
		partitionSize = 100
	}
	out := make([]COBPartition, 0, (len(ids)+partitionSize-1)/partitionSize)
	for i := 0; i < len(ids); i += partitionSize {
		end := i + partitionSize
		if end > len(ids) {
			end = len(ids)
		}
		chunk := make([]int64, end-i)
		copy(chunk, ids[i:end])
		minID, maxID := chunk[0], chunk[0]
		for _, id := range chunk[1:] {
			if id < minID {
				minID = id
			}
			if id > maxID {
				maxID = id
			}
		}
		out = append(out, COBPartition{
			PartitionNumber: len(out),
			MinAccountID:    minID,
			MaxAccountID:    maxID,
			AccountIDs:      chunk,
		})
	}
	return out
}

type LoanLockData struct {
	LoanID      int64  `json:"loanId"`
	Version     int64  `json:"version"`
	LockOwner   string `json:"lockOwner"`
	LockPlaced  string `json:"lockPlacedOn"`
	Error       string `json:"error,omitempty"`
	COBDate     string `json:"lockPlacedOnCobBusinessDate,omitempty"`
}

type BusinessStepData struct {
	StepName string `json:"stepName"`
	Order    int32  `json:"order"`
}

type COBService struct {
	store *postgres.Store
}

func NewCOBService(store *postgres.Store) *COBService {
	return &COBService{store: store}
}

func (s *COBService) ListLockedLoans(ctx context.Context, user *security.AuthenticatedUser, limit, offset int32) ([]LoanLockData, error) {
	if err := user.ValidateHasReadPermission("LOAN"); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.store.Query.ListLockedLoanAccounts(ctx, postgres.ListLockedLoanAccountsParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, err
	}
	out := make([]LoanLockData, 0, len(rows))
	for _, r := range rows {
		cobDate := ""
		if r.LockPlacedOnCobBusinessDate.Valid {
			cobDate = r.LockPlacedOnCobBusinessDate.Time.Format("2006-01-02")
		}
		out = append(out, LoanLockData{
			LoanID:     r.LoanID,
			Version:    r.Version,
			LockOwner:  r.LockOwner,
			LockPlaced: r.LockPlacedOn.Time.UTC().Format(time.RFC3339),
			Error:      r.Error.String,
			COBDate:    cobDate,
		})
	}
	return out, nil
}

func (s *COBService) PlaceLock(ctx context.Context, user *security.AuthenticatedUser, loanID int64, lockOwner string, cobDate time.Time) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("UPDATE_SCHEDULER"); err != nil {
		return nil, err
	}
	owner := strings.TrimSpace(lockOwner)
	if owner == "" {
		return nil, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.cob.lock.owner.required", "lockOwner is required.", "lockOwner"),
			},
		}
	}
	_, err := s.store.Query.PlaceLoanAccountLock(ctx, postgres.PlaceLoanAccountLockParams{
		LoanID:                      loanID,
		LockOwner:                   owner,
		LockPlacedOnCobBusinessDate: pgtype.Date{Time: cobDate.UTC(), Valid: true},
	})
	if err != nil {
		return nil, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.loan.already.locked",
			DefaultUserMessage:       "Loan account is already locked by another COB worker.",
		}
	}
	return &core.CommandProcessingResult{LoanID: &loanID, ResourceID: &loanID}, nil
}

func (s *COBService) ReleaseLock(ctx context.Context, user *security.AuthenticatedUser, loanID int64) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("UPDATE_SCHEDULER"); err != nil {
		return nil, err
	}
	if err := s.store.Query.ReleaseLoanAccountLock(ctx, loanID); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{LoanID: &loanID, ResourceID: &loanID}, nil
}

func (s *COBService) ListConfiguredJobNames(ctx context.Context, user *security.AuthenticatedUser) ([]string, error) {
	if err := user.ValidateHasReadPermission("BATCH_JOB"); err != nil {
		return nil, err
	}
	return s.store.Query.ListConfiguredJobNames(ctx)
}

func (s *COBService) GetBusinessSteps(ctx context.Context, user *security.AuthenticatedUser, jobName string) ([]BusinessStepData, error) {
	if err := user.ValidateHasReadPermission("BATCH_JOB"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListBusinessStepsByJob(ctx, strings.TrimSpace(jobName))
	if err != nil {
		return nil, err
	}
	out := make([]BusinessStepData, 0, len(rows))
	for _, r := range rows {
		out = append(out, BusinessStepData{StepName: r.StepName, Order: r.StepOrder})
	}
	return out, nil
}

func (s *COBService) ReplaceBusinessSteps(ctx context.Context, user *security.AuthenticatedUser, jobName string, steps []BusinessStepData) error {
	if err := user.ValidateHasPermissionTo("UPDATE_SCHEDULER"); err != nil {
		return err
	}
	job := strings.TrimSpace(jobName)
	if job == "" {
		return &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.cob.jobName.required", "jobName is required.", "jobName"),
			},
		}
	}
	return s.store.WithTx(ctx, func(q *postgres.Queries) error {
		if err := q.DeleteBusinessStepsByJob(ctx, job); err != nil {
			return err
		}
		for _, st := range steps {
			if err := q.InsertBusinessStep(ctx, postgres.InsertBusinessStepParams{
				JobName:   job,
				StepName:  strings.TrimSpace(st.StepName),
				StepOrder: st.Order,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}
