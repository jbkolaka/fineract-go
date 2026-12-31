package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/identity-access/internal/store/postgres"
	userdata "github.com/jbkolaka/fineract-go/identity-access/internal/useradministration/data"
	"github.com/jbkolaka/fineract-go/identity-access/internal/useradministration/domain"
	"github.com/jbkolaka/fineract-go/identity-access/internal/useradministration/exception"
)

func pgText(s string) pgtype.Text {
	if strings.TrimSpace(s) == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: strings.TrimSpace(s), Valid: true}
}

func textValue(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

func pgInt8(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func int8Ptr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	n := v.Int64
	return &n
}

func pgBoolPtr(v *bool) pgtype.Bool {
	if v == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *v, Valid: true}
}

func boolPtr(v pgtype.Bool) *bool {
	if !v.Valid {
		return nil
	}
	b := v.Bool
	return &b
}

func pgDate(t time.Time) pgtype.Date {
	return pgtype.Date{Time: t.UTC(), Valid: true}
}

func pgDatePtr(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: t.UTC(), Valid: true}
}

func datePtr(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := d.Time.UTC()
	return &t
}

func pgTimePtr(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

func timePtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time.UTC()
	return &v
}

func localDateToday() time.Time {
	now := time.Now().UTC()
	return core.Date(now.Year(), now.Month(), now.Day())
}

func userFromAuthRow(r postgres.GetUserAuthByUsernameRow) *domain.AppUser {
	u := &domain.AppUser{
		ID: r.ID, Email: r.Email, Username: r.Username, Firstname: r.Firstname, Lastname: r.Lastname,
		Password: r.Password, AccountNonExpired: r.Nonexpired, AccountNonLocked: r.Nonlocked,
		FailedLoginAttempts: int(r.FailedLoginAttempts), LoginRetryLimitEnabled: r.IsLoginRetriesEnabled,
		CredentialsNonExpired: r.NonexpiredCredentials, Enabled: r.Enabled,
		FirstTimeLoginRemaining: r.FirsttimeLoginRemaining, Deleted: r.IsDeleted,
		OfficeID: r.OfficeID, OfficeName: r.OfficeName, OfficeHierarchy: textValue(r.OfficeHierarchy),
		StaffID:                 int8Ptr(r.StaffID),
		LastTimePasswordUpdated: datePtr(r.LastTimePasswordUpdated),
		PasswordNeverExpires:    r.PasswordNeverExpires, CannotChangePassword: boolPtr(r.CannotChangePassword),
		PasswordResetRequired:       r.PasswordResetRequired,
		TemporaryPassword:           textPtr(r.TemporaryPassword),
		TemporaryPasswordExpiryTime: timePtr(r.TemporaryPasswordExpiryTime),
		IsPasswordResetEnabled:      r.IsPasswordResetEnabled,
	}
	if r.StaffDisplayName.Valid {
		s := r.StaffDisplayName.String
		u.StaffDisplayName = &s
	}
	if r.StaffOrganisationalRoleEnum.Valid {
		v := r.StaffOrganisationalRoleEnum.Int16
		u.StaffOrganisationalRoleEnum = &v
	}
	return u
}

func userFromByIDRow(r postgres.GetUserByIDRow) *domain.AppUser {
	u := &domain.AppUser{
		ID: r.ID, Email: r.Email, Username: r.Username, Firstname: r.Firstname, Lastname: r.Lastname,
		Password: r.Password, AccountNonExpired: r.Nonexpired, AccountNonLocked: r.Nonlocked,
		FailedLoginAttempts: int(r.FailedLoginAttempts), LoginRetryLimitEnabled: r.IsLoginRetriesEnabled,
		CredentialsNonExpired: r.NonexpiredCredentials, Enabled: r.Enabled,
		FirstTimeLoginRemaining: r.FirsttimeLoginRemaining, Deleted: r.IsDeleted,
		OfficeID: r.OfficeID, OfficeName: r.OfficeName, OfficeHierarchy: textValue(r.OfficeHierarchy),
		StaffID:                 int8Ptr(r.StaffID),
		LastTimePasswordUpdated: datePtr(r.LastTimePasswordUpdated),
		PasswordNeverExpires:    r.PasswordNeverExpires, CannotChangePassword: boolPtr(r.CannotChangePassword),
		PasswordResetRequired:       r.PasswordResetRequired,
		TemporaryPassword:           textPtr(r.TemporaryPassword),
		TemporaryPasswordExpiryTime: timePtr(r.TemporaryPasswordExpiryTime),
		IsPasswordResetEnabled:      r.IsPasswordResetEnabled,
	}
	if r.StaffDisplayName.Valid {
		s := r.StaffDisplayName.String
		u.StaffDisplayName = &s
	}
	if r.StaffOrganisationalRoleEnum.Valid {
		v := r.StaffOrganisationalRoleEnum.Int16
		u.StaffOrganisationalRoleEnum = &v
	}
	return u
}

func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	s := t.String
	return &s
}

func (s *AppUserService) loadRolesForUser(ctx context.Context, q *postgres.Queries, userID int64) ([]*domain.Role, error) {
	roleRows, err := q.GetUserRolesByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	roles := make([]*domain.Role, 0, len(roleRows))
	for _, rr := range roleRows {
		role := &domain.Role{ID: rr.ID, Name: rr.Name, Description: rr.Description, Disabled: rr.IsDisabled}
		codes, err := q.ListRolePermissionCodes(ctx, rr.ID)
		if err != nil {
			return nil, err
		}
		for _, code := range codes {
			role.Permissions = append(role.Permissions, &domain.Permission{Code: code})
		}
		roles = append(roles, role)
	}
	return roles, nil
}

func (s *AppUserService) loadUserByID(ctx context.Context, q *postgres.Queries, userID int64) (*domain.AppUser, error) {
	row, err := q.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.NewUserNotFoundException(userID)
		}
		return nil, err
	}
	user := userFromByIDRow(row)
	roles, err := s.loadRolesForUser(ctx, q, user.ID)
	if err != nil {
		return nil, err
	}
	user.Roles = roles
	return user, nil
}

func (s *AppUserService) loadRolesByIDs(ctx context.Context, q *postgres.Queries, ids []string) ([]*domain.Role, error) {
	allRoles, err := q.ListRoles(ctx)
	if err != nil {
		return nil, err
	}
	byID := map[int64]postgres.MRole{}
	for _, r := range allRoles {
		byID[r.ID] = r
	}
	seen := map[int64]bool{}
	result := []*domain.Role{}
	for _, raw := range ids {
		id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err != nil {
			continue
		}
		if seen[id] {
			continue
		}
		rr, ok := byID[id]
		if !ok {
			return nil, exception.NewRoleNotFoundException(id)
		}
		seen[id] = true
		role := &domain.Role{ID: rr.ID, Name: rr.Name, Description: rr.Description, Disabled: rr.IsDisabled}
		codes, err := q.ListRolePermissionCodes(ctx, rr.ID)
		if err != nil {
			return nil, err
		}
		for _, code := range codes {
			role.Permissions = append(role.Permissions, &domain.Permission{Code: code})
		}
		result = append(result, role)
	}
	return result, nil
}

func staffFromRow(id int64, officeID pgtype.Int8, officeName string, firstname, lastname, displayName, externalID, mobileNo pgtype.Text,
	isLoanOfficer, isActive pgtype.Bool, joiningDate pgtype.Date) *userdata.StaffData {
	staff := &userdata.StaffData{
		ID:          core.Int64Ptr(id),
		OfficeID:    int8Ptr(officeID),
		OfficeName:  officeName,
		Firstname:   textValue(firstname),
		Lastname:    textValue(lastname),
		DisplayName: textValue(displayName),
		ExternalID:  textValue(externalID),
		MobileNo:    textValue(mobileNo),
	}
	if isLoanOfficer.Valid {
		b := isLoanOfficer.Bool
		staff.IsLoanOfficer = &b
	}
	if isActive.Valid {
		b := isActive.Bool
		staff.IsActive = &b
	}
	if joiningDate.Valid {
		d := joiningDate.Time.UTC()
		staff.JoiningDate = &d
	}
	return staff
}

func (s *AppUserService) saveUser(ctx context.Context, q *postgres.Queries, u *domain.AppUser) error {
	return q.UpdateUser(ctx, postgres.UpdateUserParams{
		ID:                          u.ID,
		OfficeID:                    u.OfficeID,
		StaffID:                     pgInt8(u.StaffID),
		Username:                    u.Username,
		Firstname:                   u.Firstname,
		Lastname:                    u.Lastname,
		Email:                       u.Email,
		Password:                    u.Password,
		Nonexpired:                  u.AccountNonExpired,
		Nonlocked:                   u.AccountNonLocked,
		FailedLoginAttempts:         int32(u.FailedLoginAttempts),
		IsLoginRetriesEnabled:       u.LoginRetryLimitEnabled,
		NonexpiredCredentials:       u.CredentialsNonExpired,
		Enabled:                     u.Enabled,
		FirsttimeLoginRemaining:     u.FirstTimeLoginRemaining,
		IsDeleted:                   u.Deleted,
		LastTimePasswordUpdated:     pgDatePtr(u.LastTimePasswordUpdated),
		PasswordNeverExpires:        u.PasswordNeverExpires,
		CannotChangePassword:        pgBoolPtr(u.CannotChangePassword),
		PasswordResetRequired:       u.PasswordResetRequired,
		TemporaryPassword:           pgTextPtr(u.TemporaryPassword),
		TemporaryPasswordExpiryTime: pgTimePtr(u.TemporaryPasswordExpiryTime),
		IsPasswordResetEnabled:      u.IsPasswordResetEnabled,
	})
}

func pgTextPtr(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgText(*v)
}

func roleIDsFromRoles(roles []*domain.Role) []string {
	out := make([]string, 0, len(roles))
	for _, r := range roles {
		out = append(out, strconv.FormatInt(r.ID, 10))
	}
	return out
}

func stringArraysEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	set := map[string]int{}
	for _, v := range a {
		set[v]++
	}
	for _, v := range b {
		set[v]--
	}
	for _, c := range set {
		if c != 0 {
			return false
		}
	}
	return true
}
