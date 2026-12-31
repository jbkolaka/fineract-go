package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/closure/data"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/closure/exception"
	"github.com/jbkolaka/fineract-go/accounting/pkg/accounting/common"
	"github.com/jbkolaka/fineract-go/accounting/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type GLClosureService struct {
	store *postgres.Store
}

func NewGLClosureService(store *postgres.Store) *GLClosureService {
	return &GLClosureService{store: store}
}

func (s *GLClosureService) RetrieveAllGLClosures(ctx context.Context, officeID *int64) ([]data.GLClosureData, error) {
	rows, err := s.store.Query.ListGLClosures(ctx, postgres.Int8Ptr(officeID))
	if err != nil {
		return nil, err
	}
	out := make([]data.GLClosureData, 0, len(rows))
	for _, row := range rows {
		item := data.GLClosureData{
			ID:                    row.ID,
			OfficeID:              row.OfficeID,
			OfficeName:            row.OfficeName,
			ClosingDate:           datePtr(row.ClosingDate),
			Deleted:               row.IsDeleted,
			CreatedDate:           datePtr(row.CreatedDate),
			LastUpdatedDate:       datePtr(row.LastupdatedDate),
			CreatedByUserID:       postgres.Int64Value(row.CreatedByUserID),
			CreatedByUsername:     postgres.StringValue(row.CreatedByUsername),
			LastUpdatedByUserID:   postgres.Int64Value(row.LastUpdatedByUserID),
			LastUpdatedByUsername: postgres.StringValue(row.LastUpdatedByUsername),
			Comments:              postgres.StringValue(row.Comments),
		}
		out = append(out, item)
	}
	return out, nil
}

func (s *GLClosureService) RetrieveGLClosureById(ctx context.Context, closureID int64, template bool) (*data.GLClosureData, error) {
	row, err := s.store.Query.GetGLClosureByID(ctx, closureID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.NotFound(closureID)
		}
		return nil, err
	}
	item := data.GLClosureData{
		ID:                    row.ID,
		OfficeID:              row.OfficeID,
		OfficeName:            row.OfficeName,
		ClosingDate:           datePtr(row.ClosingDate),
		Deleted:               row.IsDeleted,
		CreatedDate:           datePtr(row.CreatedDate),
		LastUpdatedDate:       datePtr(row.LastupdatedDate),
		CreatedByUserID:       postgres.Int64Value(row.CreatedByUserID),
		CreatedByUsername:     postgres.StringValue(row.CreatedByUsername),
		LastUpdatedByUserID:   postgres.Int64Value(row.LastUpdatedByUserID),
		LastUpdatedByUsername: postgres.StringValue(row.LastUpdatedByUsername),
		Comments:              postgres.StringValue(row.Comments),
	}
	if template {
		offices, err := s.store.Query.ListOfficesForDropdown(ctx)
		if err != nil {
			return nil, err
		}
		item.AllowedOffices = make([]common.OfficeData, 0, len(offices))
		for _, o := range offices {
			id := o.ID
			item.AllowedOffices = append(item.AllowedOffices, common.OfficeData{
				ID:            &id,
				Name:          o.Name,
				NameDecorated: common.NameDecoratedFromHierarchy(postgres.StringValue(o.Hierarchy), o.Name),
				Hierarchy:     postgres.StringValue(o.Hierarchy),
				ParentID:      postgres.Int64Value(o.ParentID),
			})
		}
	}
	return &item, nil
}

func (s *GLClosureService) CreateGLClosure(ctx context.Context, req data.GLClosureCreateRequest, userID int64) (*data.GLClosureCreateResponse, error) {
	v := core.NewDataValidatorBuilder(nil).Resource("GLClosure")
	v.Reset().Parameter("officeId").Value(req.OfficeID).NotNull().IntegerGreaterThanZero()
	v.Reset().Parameter("closingDate").Value(req.ClosingDate).NotBlank()
	if len(req.Comments) > 500 {
		v.Reset().Parameter("comments").Value(req.Comments).NotExceedingLengthOf(500)
	}
	if v.HasError() {
		return nil, &core.PlatformApiDataValidationException{Errors: v.DataValidationErrors}
	}
	closureDate, err := core.ParseFineractDate(req.ClosingDate, "closingDate", req.DateFormat, req.Locale)
	if err != nil {
		return nil, err
	}
	officeID := *req.OfficeID
	if _, err := s.store.Query.GetOfficeByID(ctx, officeID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.office.id.invalid",
				DefaultUserMessage:       "Office with identifier " + intString(officeID) + " does not exist",
				Args:                     []any{officeID},
			}
		}
		return nil, err
	}
	today := businessDate()
	if closureDate.After(today) {
		return nil, exception.FutureDate(*closureDate)
	}
	latest, err := s.store.Query.GetLatestGLClosureByBranch(ctx, officeID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err == nil && datePtr(latest.ClosingDate) != nil && datePtr(latest.ClosingDate).After(*closureDate) {
		return nil, exception.AccountingClosed(*datePtr(latest.ClosingDate))
	}
	var comments pgtype.Text
	trimmed := strings.TrimSpace(req.Comments)
	if trimmed != "" {
		comments = postgres.TextPtr(&trimmed)
	}
	id, err := s.store.Query.CreateGLClosure(ctx, postgres.CreateGLClosureParams{
		OfficeID:    officeID,
		ClosingDate: postgres.DatePtr(closureDate),
		CreatedbyID: postgres.Int8Ptr(&userID),
		Comments:    comments,
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) || strings.Contains(err.Error(), "office_id_closing_date") {
			return nil, exception.Duplicate(officeID, *closureDate)
		}
		return nil, err
	}
	return &data.GLClosureCreateResponse{OfficeID: officeID, ResourceID: id}, nil
}

func (s *GLClosureService) UpdateGLClosure(ctx context.Context, closureID int64, req data.GLClosureUpdateRequest, userID int64) (*data.GLClosureUpdateResponse, error) {
	comments := strings.TrimSpace(req.Comments)
	if comments == "" || len(comments) > 500 {
		v := core.NewDataValidatorBuilder(nil).Resource("GLClosure")
		if comments == "" {
			v.Reset().Parameter("comments").Value(comments).NotBlank()
		} else {
			v.Reset().Parameter("comments").Value(comments).NotExceedingLengthOf(500)
		}
		return nil, &core.PlatformApiDataValidationException{Errors: v.DataValidationErrors}
	}
	existing, err := s.RetrieveGLClosureById(ctx, closureID, false)
	if err != nil {
		return nil, err
	}
	if _, err := s.store.Query.UpdateGLClosureComments(ctx, postgres.UpdateGLClosureCommentsParams{
		ID:               closureID,
		Comments:         postgres.TextPtr(&comments),
		LastmodifiedbyID: postgres.Int8Ptr(&userID),
	}); err != nil {
		return nil, err
	}
	return &data.GLClosureUpdateResponse{OfficeID: existing.OfficeID, ResourceID: closureID, Comments: comments}, nil
}

func (s *GLClosureService) DeleteGLClosure(ctx context.Context, closureID int64) (*data.GLClosureDeleteResponse, error) {
	existing, err := s.RetrieveGLClosureById(ctx, closureID, false)
	if err != nil {
		return nil, err
	}
	latest, err := s.store.Query.GetLatestGLClosureByBranch(ctx, existing.OfficeID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err == nil {
		latestDate := datePtr(latest.ClosingDate)
		if latestDate != nil && existing.ClosingDate != nil && latestDate.After(*existing.ClosingDate) {
			return nil, exception.InvalidDelete(latest.OfficeID, latest.OfficeName, *latestDate)
		}
	}
	if err := s.store.Query.DeleteGLClosure(ctx, closureID); err != nil {
		return nil, err
	}
	return &data.GLClosureDeleteResponse{OfficeID: existing.OfficeID, ResourceID: closureID}, nil
}

func datePtr(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := d.Time
	return &t
}

func businessDate() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func intString(v int64) string {
	// local helper keeps error text stable without pulling fmt into every file
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
