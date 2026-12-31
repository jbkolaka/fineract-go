package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	sec "github.com/jbkolaka/fineract-go/fineract-common/security"
	idsec "github.com/jbkolaka/fineract-go/identity-access/internal/infrastructure/security"
	"github.com/jbkolaka/fineract-go/identity-access/internal/store/postgres"
	userdata "github.com/jbkolaka/fineract-go/identity-access/internal/useradministration/data"
	"github.com/jbkolaka/fineract-go/identity-access/internal/useradministration/domain"
	"github.com/jbkolaka/fineract-go/identity-access/internal/useradministration/exception"
)

type AppUserService struct {
	store             *postgres.Store
	validator         *UserDataValidator
	maxLoginRetries   int
	forceResetOnFirst bool
}

func NewAppUserService(store *postgres.Store, maxLoginRetries int, forceResetOnFirst bool) *AppUserService {
	return &AppUserService{
		store:             store,
		validator:         NewUserDataValidator(store),
		maxLoginRetries:   maxLoginRetries,
		forceResetOnFirst: forceResetOnFirst,
	}
}

func (s *AppUserService) q() *postgres.Queries {
	return s.store.Query
}

func (s *AppUserService) RetrieveAllUsers(ctx context.Context, auth *sec.AuthenticatedUser) ([]userdata.AppUserData, error) {
	if !auth.HasAnyPermission("READ_USER", "ALL_FUNCTIONS") {
		return nil, &core.NoAuthorizationException{Message: "You are not allowed to view users."}
	}
	q := s.q()
	rows, err := q.ListUsersByHierarchy(ctx, pgText(auth.Data.OfficeHierarchy+"%"))
	if err != nil {
		return nil, err
	}
	out := []userdata.AppUserData{}
	for _, r := range rows {
		roles, err := s.loadRolesForUser(ctx, q, r.ID)
		if err != nil {
			return nil, err
		}
		selected := make([]userdata.RoleData, 0, len(roles))
		for _, role := range roles {
			selected = append(selected, userdata.RoleFromDB(role.ID, role.Name, role.Description, role.Disabled))
		}
		staff := staffFromRow(r.ID, pgtype.Int8{}, "", pgtype.Text{}, pgtype.Text{}, pgtype.Text{}, pgtype.Text{}, pgtype.Text{}, pgtype.Bool{}, pgtype.Bool{}, pgtype.Date{})
		_ = staff
		data := userdata.AppUserData{
			ID:            core.Int64Ptr(r.ID),
			Username:      r.Username,
			OfficeID:      core.Int64Ptr(r.OfficeID),
			OfficeName:    r.OfficeName,
			Firstname:     r.Firstname,
			Lastname:      r.Lastname,
			Email:         r.Email,
			SelectedRoles: selected,
		}
		if r.StaffID.Valid {
			data.StaffID = int8Ptr(r.StaffID)
			data.StaffDisplayName = textValue(r.StaffDisplayName)
		}
		out = append(out, data)
	}
	return out, nil
}

func (s *AppUserService) RetrieveUser(ctx context.Context, auth *sec.AuthenticatedUser, userID int64, template bool) (*userdata.AppUserData, error) {
	if userID != auth.Data.UserID {
		if !auth.HasAnyPermission("READ_USER", "ALL_FUNCTIONS") {
			return nil, &core.NoAuthorizationException{Message: "You are not allowed to view this user."}
		}
	}
	q := s.q()
	row, err := q.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.NewUserNotFoundException(userID)
		}
		return nil, err
	}
	user := userFromByIDRow(row)
	if user.Deleted {
		return nil, exception.NewUserNotFoundException(userID)
	}
	if !strings.HasPrefix(user.OfficeHierarchy, auth.Data.OfficeHierarchy) {
		return nil, exception.NewUserNotFoundException(userID)
	}
	roles, err := s.loadRolesForUser(ctx, q, user.ID)
	if err != nil {
		return nil, err
	}
	user.Roles = roles
	selected := make([]userdata.RoleData, 0, len(roles))
	for _, role := range roles {
		selected = append(selected, userdata.RoleFromDB(role.ID, role.Name, role.Description, role.Disabled))
	}
	allRoles, err := q.ListRoles(ctx)
	if err != nil {
		return nil, err
	}
	available := []userdata.RoleData{}
	for _, r := range allRoles {
		found := false
		for _, sel := range selected {
			if sel.ID != nil && *sel.ID == r.ID {
				found = true
				break
			}
		}
		if !found {
			available = append(available, userdata.RoleFromDB(r.ID, r.Name, r.Description, r.IsDisabled))
		}
	}
	data := &userdata.AppUserData{
		ID:                     core.Int64Ptr(user.ID),
		Username:               user.Username,
		OfficeID:               core.Int64Ptr(user.OfficeID),
		OfficeName:             user.OfficeName,
		Firstname:              user.Firstname,
		Lastname:               user.Lastname,
		Email:                  user.Email,
		PasswordNeverExpires:   &user.PasswordNeverExpires,
		IsLoginRetriesEnabled:  userdata.BoolPtr(user.LoginRetryLimitEnabled),
		IsPasswordResetAllowed: &user.IsPasswordResetEnabled,
		SelectedRoles:          selected,
		AvailableRoles:         available,
	}
	if user.StaffID != nil {
		data.StaffID = user.StaffID
		data.StaffDisplayName = textValue(row.StaffDisplayName)
		if r, err := q.GetStaffByID(ctx, *user.StaffID); err == nil {
			data.Staff = &userdata.StaffData{
				ID:          core.Int64Ptr(r.ID),
				OfficeID:    int8Ptr(r.OfficeID),
				OfficeName:  r.OfficeName,
				Firstname:   textValue(r.Firstname),
				Lastname:    textValue(r.Lastname),
				DisplayName: r.DisplayName,
				ExternalID:  textValue(r.ExternalID),
				MobileNo:    textValue(r.MobileNo),
			}
		}
	}
	if user.StaffOrganisationalRoleEnum != nil {
		data.StaffOrganisationalRoleEnum = user.StaffOrganisationalRoleEnum
	}
	if template {
		offices, err := q.ListOfficesForDropdown(ctx)
		if err != nil {
			return nil, err
		}
		officeList := make([]userdata.OfficeData, 0, len(offices))
		for _, o := range offices {
			officeList = append(officeList, userdata.OfficeData{ID: core.Int64Ptr(o.ID), Name: o.Name})
		}
		data.AllowedOffices = officeList
	}
	return data, nil
}

func (s *AppUserService) RetrieveNewUserDetails(ctx context.Context, auth *sec.AuthenticatedUser) (*userdata.AppUserData, error) {
	if !auth.HasAnyPermission("CREATE_USER", "ALL_FUNCTIONS") {
		return nil, &core.NoAuthorizationException{Message: "You are not allowed to create users."}
	}
	q := s.q()
	offices, err := q.ListOfficesForDropdown(ctx)
	if err != nil {
		return nil, err
	}
	roles, err := q.ListRoles(ctx)
	if err != nil {
		return nil, err
	}
	officeList := make([]userdata.OfficeData, 0, len(offices))
	for _, o := range offices {
		officeList = append(officeList, userdata.OfficeData{ID: core.Int64Ptr(o.ID), Name: o.Name})
	}
	roleList := make([]userdata.RoleData, 0, len(roles))
	for _, r := range roles {
		if !r.IsDisabled {
			roleList = append(roleList, userdata.RoleFromDB(r.ID, r.Name, r.Description, r.IsDisabled))
		}
	}
	return &userdata.AppUserData{AllowedOffices: officeList, AvailableRoles: roleList}, nil
}

func (s *AppUserService) CreateUser(ctx context.Context, auth *sec.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if !auth.HasAnyPermission("CREATE_USER", "ALL_FUNCTIONS") {
		return nil, &core.NoAuthorizationException{Message: "You are not allowed to create users."}
	}
	err := s.validator.ValidateForCreate(cmd)
	if err != nil {
		return nil, err
	}
	q := s.q()
	officeID := *cmd.ExtractLong("officeId")
	office, err := q.GetOfficeByID(ctx, officeID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.NewOfficeNotFoundException(officeID)
		}
		return nil, err
	}
	roleIDs := arrayToStrings(cmd, "roles")
	if len(roleIDs) == 0 {
		return nil, &core.PlatformDataIntegrityException{GlobalisationMessageCode: "error.msg.user.roles.not.provided", DefaultUserMessage: "User roles not provided."}
	}
	roles, err := s.loadRolesByIDs(ctx, q, roleIDs)
	if err != nil {
		return nil, err
	}
	var staffID *int64
	if cmd.HasParameter("staffId") {
		sidPtr := cmd.ExtractLong("staffId")
		if sidPtr != nil && *sidPtr > 0 {
			sid := *sidPtr
			staff, err := q.GetStaffByIDAndOffice(ctx, postgres.GetStaffByIDAndOfficeParams{ID: sid, OfficeID: pgInt8(&officeID)})
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return nil, exception.NewStaffNotFoundException(sid)
				}
				return nil, err
			}
			_ = staff
			staffID = &sid
		}
	}
	sendPtr := cmd.ExtractBoolean("sendPasswordToEmail")
	sendPasswordToEmail := false
	if sendPtr != nil {
		sendPasswordToEmail = *sendPtr
	}
	var rawPassword string
	if sendPasswordToEmail {
		rawPassword = idsec.RandomPasswordGenerator(13)
	} else {
		rawPassword = cmd.ExtractString("password")
	}
	encoded, err := idsec.EncodePassword(rawPassword)
	if err != nil {
		return nil, err
	}
	user := &domain.AppUser{
		Username: cmd.ExtractString("username"), Firstname: cmd.ExtractString("firstname"), Lastname: cmd.ExtractString("lastname"),
		Email: cmd.ExtractString("email"), OfficeID: office.ID, OfficeName: office.Name, OfficeHierarchy: textValue(office.Hierarchy),
		StaffID: staffID, Password: encoded, AccountNonExpired: true, AccountNonLocked: true, CredentialsNonExpired: true,
		Enabled: true, FirstTimeLoginRemaining: true, LoginRetryLimitEnabled: true, PasswordNeverExpires: false,
		PasswordResetRequired: s.forceResetOnFirst, Roles: roles, LastTimePasswordUpdated: ptrTime(localDateToday()),
	}
	loginRetryLimitEnabledPtr := cmd.ExtractBoolean("isLoginRetriesEnabled")
	loginRetryLimitEnabled := false
	if loginRetryLimitEnabledPtr != nil {
		loginRetryLimitEnabled = *loginRetryLimitEnabledPtr
	}
	if cmd.HasParameter("isLoginRetriesEnabled") {
		user.LoginRetryLimitEnabled = loginRetryLimitEnabled
	}
	passwordResetAllowed := false
	if cmd.HasParameter("isPasswordResetAllowed") {
		if v := cmd.ExtractBoolean("isPasswordResetAllowed"); v != nil {
			passwordResetAllowed = *v
		}
	}
	user.IsPasswordResetEnabled = passwordResetAllowed
	b := false
	user.CannotChangePassword = &b
	id, err := q.CreateUser(ctx, postgres.CreateUserParams{
		OfficeID: office.ID, StaffID: pgInt8(staffID), Username: user.Username, Firstname: user.Firstname,
		Lastname: user.Lastname, Email: user.Email, Password: user.Password, Nonexpired: true, Nonlocked: true,
		IsLoginRetriesEnabled: user.LoginRetryLimitEnabled, NonexpiredCredentials: true,
		Enabled: true, FirsttimeLoginRemaining: true, IsDeleted: false,
		LastTimePasswordUpdated: pgDate(localDateToday()),
		PasswordNeverExpires:    user.PasswordNeverExpires, CannotChangePassword: pgBoolPtr(user.CannotChangePassword),
		PasswordResetRequired: user.PasswordResetRequired, IsPasswordResetEnabled: passwordResetAllowed,
	})
	if err != nil {
		if strings.Contains(err.Error(), "username_org") {
			return nil, &core.PlatformDataIntegrityException{GlobalisationMessageCode: "error.msg.user.duplicate.username", DefaultUserMessage: "Username already exists for this organization."}
		}
		return nil, err
	}
	if err := q.DeleteUserRoles(ctx, id); err != nil {
		return nil, err
	}
	for _, role := range roles {
		if err := q.CreateUserRole(ctx, postgres.CreateUserRoleParams{AppuserID: id, RoleID: role.ID}); err != nil {
			return nil, err
		}
	}
	return &core.CommandProcessingResult{ResourceID: &id, OfficeID: &office.ID}, nil
}

func (s *AppUserService) UpdateUser(ctx context.Context, auth *sec.AuthenticatedUser, userID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if !auth.HasAnyPermission("UPDATE_USER", "ALL_FUNCTIONS") {
		return nil, &core.NoAuthorizationException{Message: "You are not allowed to update users."}
	}
	err := s.validator.ValidateForUpdate(cmd, auth)
	if err != nil {
		return nil, err
	}
	q := s.q()
	user, err := s.loadUserByID(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	if user.Deleted {
		return nil, exception.NewUserNotFoundException(userID)
	}
	if !strings.HasPrefix(user.OfficeHierarchy, auth.Data.OfficeHierarchy) {
		return nil, exception.NewUserNotFoundException(userID)
	}
	targetIsSelf := userID == auth.Data.UserID
	changes := map[string]any{}
	// password
	var encodedPassword *string
	if cmd.HasParameter("password") {
		raw := cmd.ExtractString("password")
		if !idsec.MatchesPassword(raw, user.Password) {
			enc, err := idsec.EncodePassword(raw)
			if err != nil {
				return nil, err
			}
			// check previous passwords
			prevs, err := q.ListPreviousPasswords(ctx, user.ID)
			if err != nil {
				return nil, err
			}
			for _, p := range prevs {
				if idsec.MatchesPassword(raw, p) {
					return nil, exception.NewPasswordPreviouslyUsedException()
				}
			}
			encodedPassword = &enc
		}
	}
	if encodedPassword != nil {
		if user.CannotChangePassword != nil && *user.CannotChangePassword {
			return nil, &core.NoAuthorizationException{Message: "You are not allowed to change password."}
		}
		changes["password"] = true
	}
	// officeId
	newOfficeID := user.OfficeID
	if cmd.HasParameter("officeId") {
		oidPtr := cmd.ExtractLong("officeId")
		if oidPtr != nil {
			oid := *oidPtr
			if oid != user.OfficeID {
				newOfficeID = oid
				changes["officeId"] = oid
			}
		}
	}
	// staffId
	var newStaffID *int64
	staffChanged := false
	if cmd.HasParameter("staffId") {
		sidPtr := cmd.ExtractLong("staffId")
		sid := int64(0)
		if sidPtr != nil {
			sid = *sidPtr
		}
		if sid <= 0 {
			newStaffID = nil
			if user.StaffID != nil {
				staffChanged = true
				changes["staffId"] = nil
			}
		} else {
			if user.StaffID == nil || *user.StaffID != sid {
				staffChanged = true
				changes["staffId"] = sid
			}
			newStaffID = &sid
		}
	} else {
		newStaffID = user.StaffID
	}
	// roles
	var newRoles []*domain.Role
	rolesChanged := false
	if cmd.HasParameter("roles") {
		roleIDs := arrayToStrings(cmd, "roles")
		loaded, err := s.loadRolesByIDs(ctx, q, roleIDs)
		if err != nil {
			return nil, err
		}
		currentIDs := roleIDsFromRoles(user.Roles)
		if !stringArraysEqual(currentIDs, roleIDs) {
			rolesChanged = true
			changes["roles"] = roleIDs
		}
		newRoles = loaded
	} else {
		newRoles = user.Roles
	}
	// username
	if cmd.HasParameter("username") {
		newUsername := cmd.ExtractString("username")
		if newUsername != user.Username {
			changes["username"] = newUsername
			user.Username = newUsername
		}
	}
	if cmd.HasParameter("firstname") {
		v := cmd.ExtractString("firstname")
		if v != user.Firstname {
			changes["firstname"] = v
			user.Firstname = v
		}
	}
	if cmd.HasParameter("lastname") {
		v := cmd.ExtractString("lastname")
		if v != user.Lastname {
			changes["lastname"] = v
			user.Lastname = v
		}
	}
	if cmd.HasParameter("email") {
		v := cmd.ExtractString("email")
		if v != user.Email {
			changes["email"] = v
			user.Email = v
		}
	}
	// passwordNeverExpires
	if cmd.HasParameter("passwordNeverExpires") {
		ptr := cmd.ExtractBoolean("passwordNeverExpires")
		v := false
		if ptr != nil {
			v = *ptr
		}
		if v != user.PasswordNeverExpires {
			changes["passwordNeverExpires"] = v
			user.PasswordNeverExpires = v
		}
	}
	// isLoginRetriesEnabled
	if cmd.HasParameter("isLoginRetriesEnabled") {
		ptr := cmd.ExtractBoolean("isLoginRetriesEnabled")
		v := false
		if ptr != nil {
			v = *ptr
		}
		if v != user.LoginRetryLimitEnabled {
			changes["isLoginRetriesEnabled"] = v
			user.LoginRetryLimitEnabled = v
		}
	}
	// isPasswordResetAllowed
	if cmd.HasParameter("isPasswordResetAllowed") {
		ptr := cmd.ExtractBoolean("isPasswordResetAllowed")
		v := false
		if ptr != nil {
			v = *ptr
		}
		if v != user.IsPasswordResetEnabled {
			changes["isPasswordResetAllowed"] = v
			user.IsPasswordResetEnabled = v
		}
	}
	// self protection
	if targetIsSelf && !auth.HasAnyPermission("ALL_FUNCTIONS") {
		if _, ok := changes["roles"]; ok {
			return nil, &core.NoAuthorizationException{Message: "You are not allowed to change your own roles."}
		}
		if _, ok := changes["officeId"]; ok {
			return nil, &core.NoAuthorizationException{Message: "You are not allowed to change your own office."}
		}
	}
	// system user username guard
	if user.ID == 1 && cmd.HasParameter("username") {
		newUsername := cmd.ExtractString("username")
		if newUsername != user.Username {
			return nil, &core.NoAuthorizationException{Message: "System user username cannot be changed."}
		}
	}
	// office change + staff validation
	if newOfficeID != user.OfficeID {
		office, err := q.GetOfficeByID(ctx, newOfficeID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, exception.NewOfficeNotFoundException(newOfficeID)
			}
			return nil, err
		}
		user.OfficeID = office.ID
		user.OfficeName = office.Name
		user.OfficeHierarchy = textValue(office.Hierarchy)
	}
	if staffChanged {
		if newStaffID != nil {
			staff, err := q.GetStaffByIDAndOffice(ctx, postgres.GetStaffByIDAndOfficeParams{ID: *newStaffID, OfficeID: pgInt8(&user.OfficeID)})
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return nil, exception.NewStaffNotFoundException(*newStaffID)
				}
				return nil, err
			}
			_ = staff
		}
		user.StaffID = newStaffID
	}
	if rolesChanged {
		user.Roles = newRoles
	}
	if encodedPassword != nil {
		// save previous password
		if user.Password != "" {
			if err := q.InsertPreviousPassword(ctx, postgres.InsertPreviousPasswordParams{UserID: user.ID, Password: user.Password, RemovalDate: pgtype.Date{}}); err != nil {
				return nil, err
			}
		}
		user.Password = *encodedPassword
		if s.forceResetOnFirst && !targetIsSelf {
			user.PasswordResetRequired = true
		}
	}
	if len(changes) == 0 {
		return &core.CommandProcessingResult{ResourceID: &userID, OfficeID: &user.OfficeID, Changes: changes}, nil
	}
	// apply password reset required changes for password updates by others
	if _, ok := changes["password"]; ok && !targetIsSelf {
		user.PasswordResetRequired = true
	}
	if err := s.saveUser(ctx, q, user); err != nil {
		return nil, err
	}
	if rolesChanged {
		if err := q.DeleteUserRoles(ctx, user.ID); err != nil {
			return nil, err
		}
		for _, role := range newRoles {
			if err := q.CreateUserRole(ctx, postgres.CreateUserRoleParams{AppuserID: user.ID, RoleID: role.ID}); err != nil {
				return nil, err
			}
		}
	}
	return &core.CommandProcessingResult{ResourceID: &userID, OfficeID: &user.OfficeID, Changes: changes}, nil
}

func (s *AppUserService) ChangeUserPassword(ctx context.Context, auth *sec.AuthenticatedUser, userID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if userID != auth.Data.UserID {
		if !auth.HasAnyPermission("CHANGEPWD_USER", "ALL_FUNCTIONS") {
			return nil, &core.NoAuthorizationException{Message: "You are not allowed to change this user's password."}
		}
	}
	err := s.validator.ValidateForChangePassword(cmd, auth)
	if err != nil {
		return nil, err
	}
	q := s.q()
	user, err := s.loadUserByID(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	if user.Deleted {
		return nil, exception.NewUserNotFoundException(userID)
	}
	if !strings.HasPrefix(user.OfficeHierarchy, auth.Data.OfficeHierarchy) {
		return nil, exception.NewUserNotFoundException(userID)
	}
	raw := cmd.ExtractString("password")
	if idsec.MatchesPassword(raw, user.Password) {
		return nil, exception.NewPasswordMustBeDifferentException()
	}
	prevs, err := q.ListPreviousPasswords(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	for _, p := range prevs {
		if idsec.MatchesPassword(raw, p) {
			return nil, exception.NewPasswordPreviouslyUsedException()
		}
	}
	encoded, err := idsec.EncodePassword(raw)
	if err != nil {
		return nil, err
	}
	if user.Password != "" {
		if err := q.InsertPreviousPassword(ctx, postgres.InsertPreviousPasswordParams{UserID: user.ID, Password: user.Password, RemovalDate: pgtype.Date{}}); err != nil {
			return nil, err
		}
	}
	user.Password = encoded
	user.PasswordResetRequired = false
	user.LastTimePasswordUpdated = ptrTime(localDateToday())
	if err := s.saveUser(ctx, q, user); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &userID, OfficeID: &user.OfficeID, Changes: map[string]any{"password": true}}, nil
}

func (s *AppUserService) DeleteUser(ctx context.Context, auth *sec.AuthenticatedUser, userID int64) (*core.CommandProcessingResult, error) {
	if !auth.HasAnyPermission("DELETE_USER", "ALL_FUNCTIONS") {
		return nil, &core.NoAuthorizationException{Message: "You are not allowed to delete users."}
	}
	q := s.q()
	user, err := s.loadUserByID(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	if user.Deleted {
		return nil, exception.NewUserNotFoundException(userID)
	}
	if !strings.HasPrefix(user.OfficeHierarchy, auth.Data.OfficeHierarchy) {
		return nil, exception.NewUserNotFoundException(userID)
	}
	if user.ID == 1 {
		return nil, &core.NoAuthorizationException{Message: "System user cannot be deleted."}
	}
	if err := user.Delete(); err != nil {
		return nil, err
	}
	if err := q.SoftDeleteUser(ctx, postgres.SoftDeleteUserParams{ID: user.ID, Username: fmt.Sprintf("%d_DELETED_%s", user.ID, user.Username)}); err != nil {
		return nil, err
	}
	if err := q.DeleteUserRoles(ctx, user.ID); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &user.ID, OfficeID: &user.OfficeID}, nil
}

func (s *AppUserService) Authenticate(ctx context.Context, username, password string) (*idsec.AuthenticatedUserData, error) {
	q := s.q()
	row, err := q.GetUserAuthByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, idsec.NewUnAuthenticatedUserException()
		}
		return nil, err
	}
	user := userFromAuthRow(row)
	if user.Deleted || !user.Enabled || !user.AccountNonLocked || !user.AccountNonExpired || !user.CredentialsNonExpired {
		return nil, idsec.NewUnAuthenticatedUserException()
	}
	roles, err := s.loadRolesForUser(ctx, q, user.ID)
	if err != nil {
		return nil, err
	}
	user.Roles = roles
	ok := user.HasValidTemporaryPasswordOrPassword(password, idsec.MatchesPassword)
	if !ok {
		if s.maxLoginRetries > 0 && user.LoginRetryLimitEnabled {
			user.FailedLoginAttempts++
			if user.FailedLoginAttempts >= s.maxLoginRetries {
				user.AccountNonLocked = false
			}
			_ = s.saveUser(ctx, q, user)
		}
		return nil, idsec.NewUnAuthenticatedUserException()
	}
	if user.FailedLoginAttempts > 0 {
		user.FailedLoginAttempts = 0
		_ = s.saveUser(ctx, q, user)
	}
	perms := user.PopulateGrantedAuthorities()
	roleNames := []string{}
	for _, r := range user.Roles {
		roleNames = append(roleNames, r.Name)
	}
	data := &idsec.AuthenticatedUserData{
		Username: user.Username, UserID: core.Int64Ptr(user.ID),
		Base64EncodedAuthenticationKey:    idsec.Base64EncodedAuthenticationKey(username, password),
		Authenticated:                     true,
		OfficeID:                          core.Int64Ptr(user.OfficeID),
		OfficeName:                        user.OfficeName,
		OfficeHierarchy:                   user.OfficeHierarchy,
		StaffID:                           user.StaffID,
		Roles:                             roleNames,
		Permissions:                       perms,
		IsTwoFactorAuthenticationRequired: false,
	}
	if user.StaffDisplayName != nil {
		data.StaffDisplayName = *user.StaffDisplayName
	}
	if user.StaffOrganisationalRoleEnum != nil {
		v := *user.StaffOrganisationalRoleEnum
		data.OrganisationalRole = idsec.OrganisationalRoleOption(&v)
	}
	if user.PasswordResetRequired {
		data.ShouldRenewPassword = true
		return data, idsec.NewPasswordResetRequiredException(data)
	}
	data.ShouldRenewPassword = false
	return data, nil
}

// RetrieveAuthenticatedUserByID loads an active user's JWT claims/permissions for token refresh.
func (s *AppUserService) RetrieveAuthenticatedUserByID(ctx context.Context, userID int64) (*idsec.AuthenticatedUserData, error) {
	q := s.q()
	user, err := s.loadUserByID(ctx, q, userID)
	if err != nil {
		return nil, idsec.NewUnAuthenticatedUserException()
	}
	if user.Deleted || !user.Enabled || !user.AccountNonLocked || !user.AccountNonExpired || !user.CredentialsNonExpired {
		return nil, idsec.NewUnAuthenticatedUserException()
	}
	roles, err := s.loadRolesForUser(ctx, q, user.ID)
	if err != nil {
		return nil, err
	}
	user.Roles = roles
	roleNames := make([]string, 0, len(user.Roles))
	for _, r := range user.Roles {
		roleNames = append(roleNames, r.Name)
	}
	data := &idsec.AuthenticatedUserData{
		Username:        user.Username,
		UserID:          core.Int64Ptr(user.ID),
		Authenticated:   true,
		OfficeID:        core.Int64Ptr(user.OfficeID),
		OfficeName:      user.OfficeName,
		OfficeHierarchy: user.OfficeHierarchy,
		StaffID:         user.StaffID,
		Roles:           roleNames,
		Permissions:     user.PopulateGrantedAuthorities(),
	}
	if user.StaffDisplayName != nil {
		data.StaffDisplayName = *user.StaffDisplayName
	}
	return data, nil
}

func ptrTime(t time.Time) *time.Time { return &t }
