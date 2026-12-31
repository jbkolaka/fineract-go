package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jbkolaka/fineract-go/client-organisation/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// StaffData mirrors org.apache.fineract.organisation.staff.data.StaffData.
type StaffData struct {
	ID              int64   `json:"id"`
	OfficeID        int64   `json:"officeId"`
	OfficeName      string  `json:"officeName"`
	FirstName       string  `json:"firstname,omitempty"`
	LastName        string  `json:"lastname,omitempty"`
	DisplayName     string  `json:"displayName"`
	MobileNo        string  `json:"mobileNo,omitempty"`
	ExternalID      string  `json:"externalId,omitempty"`
	IsLoanOfficer   bool    `json:"isLoanOfficer"`
	IsActive        bool    `json:"isActive"`
	JoiningDate     string  `json:"joiningDate,omitempty"`
	OfficeHierarchy string  `json:"-"`
}

// StaffService translates StaffReadPlatformService and StaffWritePlatformService.
type StaffService struct {
	store *postgres.Store
}

func NewStaffService(store *postgres.Store) *StaffService {
	return &StaffService{store: store}
}

func (s *StaffService) ListStaff(ctx context.Context, user *security.AuthenticatedUser, officeID *int64, loanOfficersOnly, activeOnly *bool) ([]StaffData, error) {
	if err := user.ValidateHasReadPermission("STAFF"); err != nil {
		return nil, err
	}
	params := postgres.ListStaffByHierarchyParams{
		Hierarchy: pgtype.Text{String: user.Data.OfficeHierarchy + "%", Valid: true},
	}
	if officeID != nil {
		params.OfficeID = pgtype.Int8{Int64: *officeID, Valid: true}
	}
	if loanOfficersOnly != nil {
		params.LoanOfficersOnly = pgtype.Bool{Bool: *loanOfficersOnly, Valid: true}
	}
	if activeOnly != nil {
		params.IsActive = pgtype.Bool{Bool: *activeOnly, Valid: true}
	}
	rows, err := s.store.Query.ListStaffByHierarchy(ctx, params)
	if err != nil {
		return nil, err
	}
	out := make([]StaffData, 0, len(rows))
	for _, r := range rows {
		out = append(out, staffFromRow(r.ID, r.OfficeID, r.OfficeName, r.OfficeHierarchy, r.Firstname, r.Lastname, r.DisplayName, r.MobileNo, r.ExternalID, r.IsLoanOfficer, r.IsActive, r.JoiningDate))
	}
	return out, nil
}

func (s *StaffService) GetStaff(ctx context.Context, user *security.AuthenticatedUser, id int64) (*StaffData, error) {
	if err := user.ValidateHasReadPermission("STAFF"); err != nil {
		return nil, err
	}
	r, err := s.store.Query.GetStaffDetailByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.staff.id.invalid",
				DefaultUserMessage:       fmt.Sprintf("Staff with identifier %d does not exist.", id),
				Args:                     []any{id},
			}
		}
		return nil, err
	}
	if err := user.ValidateAccessRights(r.OfficeHierarchy.String); err != nil {
		return nil, err
	}
	d := staffFromRow(r.ID, r.OfficeID, r.OfficeName, r.OfficeHierarchy, r.Firstname, r.Lastname, r.DisplayName, r.MobileNo, r.ExternalID, r.IsLoanOfficer, r.IsActive, r.JoiningDate)
	return &d, nil
}

func (s *StaffService) CreateStaff(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("STAFF"); err != nil {
		return nil, err
	}
	officeID := cmd.ExtractLong("officeId")
	first := cmd.ExtractString("firstname")
	last := cmd.ExtractString("lastname")
	var errs []core.ApiParameterError
	if officeID == nil || *officeID <= 0 {
		errs = append(errs, core.ParameterError("validation.msg.staff.officeId.cannot.be.blank", "officeId is required.", "officeId"))
	}
	if first == "" {
		errs = append(errs, core.ParameterError("validation.msg.staff.firstname.cannot.be.blank", "firstname is required.", "firstname"))
	}
	if last == "" {
		errs = append(errs, core.ParameterError("validation.msg.staff.lastname.cannot.be.blank", "lastname is required.", "lastname"))
	}
	if len(errs) > 0 {
		return nil, &core.PlatformApiDataValidationException{Errors: errs}
	}
	display := strings.TrimSpace(last + ", " + first)
	isLoanOfficer := cmd.BooleanPrimitiveValueOfParameterNamed("isLoanOfficer")
	isActive := true
	if b := cmd.ExtractBoolean("isActive"); b != nil {
		isActive = *b
	}
	var joinDate pgtype.Date
	if jd, err := cmd.LocalDate("joiningDate"); err != nil {
		return nil, err
	} else if jd != nil {
		joinDate = postgres.Date(*jd)
	}
	id, err := s.store.Query.CreateStaff(ctx, postgres.CreateStaffParams{
		OfficeID:      pgtype.Int8{Int64: *officeID, Valid: true},
		Firstname:     postgres.Text(first),
		Lastname:      postgres.Text(last),
		DisplayName:   display,
		MobileNo:      postgres.Text(cmd.ExtractString("mobileNo")),
		ExternalID:    postgres.Text(cmd.ExtractString("externalId")),
		IsLoanOfficer: isLoanOfficer,
		IsActive:      isActive,
		JoiningDate:   joinDate,
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.staff.duplicate.record",
				DefaultUserMessage:       "Staff with this display name or externalId already exists.",
			}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id, OfficeID: officeID}, nil
}

func (s *StaffService) UpdateStaff(ctx context.Context, user *security.AuthenticatedUser, id int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasUpdatePermission("STAFF"); err != nil {
		return nil, err
	}
	existing, err := s.store.Query.GetStaffDetailByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.staff.id.invalid",
				DefaultUserMessage:       fmt.Sprintf("Staff with identifier %d does not exist.", id),
			}
		}
		return nil, err
	}
	if err := user.ValidateAccessRights(existing.OfficeHierarchy.String); err != nil {
		return nil, err
	}
	officeID := existing.OfficeID.Int64
	if v := cmd.ExtractLong("officeId"); v != nil && *v > 0 {
		officeID = *v
	}
	first := existing.Firstname.String
	if cmd.HasParameter("firstname") {
		first = cmd.ExtractString("firstname")
	}
	last := existing.Lastname.String
	if cmd.HasParameter("lastname") {
		last = cmd.ExtractString("lastname")
	}
	mobile := existing.MobileNo.String
	if cmd.HasParameter("mobileNo") {
		mobile = cmd.ExtractString("mobileNo")
	}
	extID := existing.ExternalID.String
	if cmd.HasParameter("externalId") {
		extID = cmd.ExtractString("externalId")
	}
	isLO := existing.IsLoanOfficer
	if b := cmd.ExtractBoolean("isLoanOfficer"); b != nil {
		isLO = *b
	}
	isActive := existing.IsActive
	if b := cmd.ExtractBoolean("isActive"); b != nil {
		isActive = *b
	}
	joinDate := existing.JoiningDate
	if jd, err := cmd.LocalDate("joiningDate"); err != nil {
		return nil, err
	} else if jd != nil {
		joinDate = postgres.Date(*jd)
	}
	display := strings.TrimSpace(last + ", " + first)
	if err := s.store.Query.UpdateStaff(ctx, postgres.UpdateStaffParams{
		ID:            id,
		OfficeID:      pgtype.Int8{Int64: officeID, Valid: true},
		Firstname:     postgres.Text(first),
		Lastname:      postgres.Text(last),
		DisplayName:   display,
		MobileNo:      postgres.Text(mobile),
		ExternalID:    postgres.Text(extID),
		IsLoanOfficer: isLO,
		IsActive:      isActive,
		JoiningDate:   joinDate,
	}); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id, OfficeID: &officeID}, nil
}

func staffFromRow(id int64, officeID pgtype.Int8, officeName string, hierarchy, first, last pgtype.Text, display string, mobile, ext pgtype.Text, isLO, isActive bool, joinDate pgtype.Date) StaffData {
	d := StaffData{
		ID:              id,
		OfficeID:        officeID.Int64,
		OfficeName:      officeName,
		OfficeHierarchy: hierarchy.String,
		FirstName:       first.String,
		LastName:        last.String,
		DisplayName:     display,
		MobileNo:        mobile.String,
		ExternalID:      ext.String,
		IsLoanOfficer:   isLO,
		IsActive:        isActive,
	}
	if joinDate.Valid {
		d.JoiningDate = joinDate.Time.Format("2006-01-02")
	}
	return d
}
