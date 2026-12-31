package service

import (
	"context"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jbkolaka/fineract-go/loan/internal/store/postgres"
)

type DelinquencyRangeData struct {
	ID             int64  `json:"id"`
	Classification string `json:"classification"`
	MinAgeDays     int32  `json:"minimumAgeDays"`
	MaxAgeDays     *int32 `json:"maximumAgeDays,omitempty"`
}

type DelinquencyBucketData struct {
	ID     int64                  `json:"id"`
	Name   string                 `json:"name"`
	Ranges []DelinquencyRangeData `json:"ranges,omitempty"`
}

// ClassifyOverdueDays selects the matching delinquency range for a given overdue day count.
func ClassifyOverdueDays(days int32, ranges []DelinquencyRangeData) *DelinquencyRangeData {
	if days <= 0 {
		return nil
	}
	for i := range ranges {
		r := &ranges[i]
		if days < r.MinAgeDays {
			continue
		}
		if r.MaxAgeDays == nil || days <= *r.MaxAgeDays {
			return r
		}
	}
	return nil
}

type DelinquencyService struct {
	store *postgres.Store
}

func NewDelinquencyService(store *postgres.Store) *DelinquencyService {
	return &DelinquencyService{store: store}
}

func (s *DelinquencyService) ListRanges(ctx context.Context, user *security.AuthenticatedUser) ([]DelinquencyRangeData, error) {
	if err := user.ValidateHasReadPermission("DELINQUENCY_RANGE"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListDelinquencyRanges(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]DelinquencyRangeData, 0, len(rows))
	for _, r := range rows {
		d := DelinquencyRangeData{ID: r.ID, Classification: r.Classification, MinAgeDays: r.MinAgeDays}
		if r.MaxAgeDays.Valid {
			v := r.MaxAgeDays.Int32
			d.MaxAgeDays = &v
		}
		out = append(out, d)
	}
	return out, nil
}

func (s *DelinquencyService) CreateRange(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("DELINQUENCY_RANGE"); err != nil {
		return nil, err
	}
	class := cmd.ExtractString("classification")
	minDays := cmd.ExtractIntegerSansLocale("minimumAgeDays")
	if class == "" || minDays == nil || *minDays < 1 {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.delinquencyrange.required", "classification and minimumAgeDays >= 1 are required.", "minimumAgeDays"),
		}}
	}
	var maxDays pgtype.Int4
	if md := cmd.ExtractIntegerSansLocale("maximumAgeDays"); md != nil {
		if *md < *minDays {
			return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.delinquencyrange.invalid.max", "maximumAgeDays must be >= minimumAgeDays.", "maximumAgeDays"),
			}}
		}
		maxDays = pgtype.Int4{Int32: int32(*md), Valid: true}
	}
	id, err := s.store.Query.CreateDelinquencyRange(ctx, postgres.CreateDelinquencyRangeParams{
		Classification: class, MinAgeDays: int32(*minDays), MaxAgeDays: maxDays,
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *DelinquencyService) ListBuckets(ctx context.Context, user *security.AuthenticatedUser) ([]DelinquencyBucketData, error) {
	if err := user.ValidateHasReadPermission("DELINQUENCY_BUCKET"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListDelinquencyBuckets(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]DelinquencyBucketData, 0, len(rows))
	for _, b := range rows {
		bd := DelinquencyBucketData{ID: b.ID, Name: b.Name}
		if ranges, err := s.store.Query.ListRangesForBucket(ctx, b.ID); err == nil {
			for _, r := range ranges {
				d := DelinquencyRangeData{ID: r.ID, Classification: r.Classification, MinAgeDays: r.MinAgeDays}
				if r.MaxAgeDays.Valid {
					v := r.MaxAgeDays.Int32
					d.MaxAgeDays = &v
				}
				bd.Ranges = append(bd.Ranges, d)
			}
		}
		out = append(out, bd)
	}
	return out, nil
}

func (s *DelinquencyService) CreateBucket(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("DELINQUENCY_BUCKET"); err != nil {
		return nil, err
	}
	name := cmd.ExtractString("name")
	if name == "" {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.delinquencybucket.name.required", "name is required.", "name"),
		}}
	}
	var id int64
	err := s.store.WithTx(ctx, func(q *postgres.Queries) error {
		bid, err := q.CreateDelinquencyBucket(ctx, name)
		if err != nil {
			return err
		}
		id = bid
		if raw, ok := cmd.Value["ranges"].([]any); ok {
			for _, item := range raw {
				if rf, ok := item.(float64); ok && rf > 0 {
					if err := q.AddDelinquencyBucketMapping(ctx, postgres.AddDelinquencyBucketMappingParams{
						DelinquencyBucketID: bid, DelinquencyRangeID: int64(rf),
					}); err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}
