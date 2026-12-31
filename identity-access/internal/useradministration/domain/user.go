// Package domain holds the Go translation of AppUser, Role and Permission.
package domain

import (
	"strconv"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	userdata "github.com/jbkolaka/fineract-go/identity-access/internal/useradministration/data"
)

const SystemUserName = "system"

// Permission mirrors org.apache.fineract.useradministration.domain.Permission.
type Permission struct {
	ID              int64
	Grouping        string
	Code            string
	EntityName      string
	ActionName      string
	CanMakerChecker bool
}

func NewPermission(grouping, entityName, actionName string) *Permission {
	return &Permission{
		Grouping: grouping, EntityName: entityName, ActionName: actionName,
		Code: actionName + "_" + entityName, CanMakerChecker: false,
	}
}

func (p *Permission) HasCode(checkCode string) bool {
	return strings.EqualFold(p.Code, checkCode)
}

func (p *Permission) EnableMakerChecker(canMakerChecker bool) bool {
	changed := p.CanMakerChecker != canMakerChecker
	p.CanMakerChecker = canMakerChecker
	return changed
}

func (p *Permission) UpdateEntityName(newEntityName string) {
	p.EntityName = newEntityName
	p.Code = p.ActionName + "_" + p.EntityName
}

// Role mirrors org.apache.fineract.useradministration.domain.Role.
type Role struct {
	ID          int64
	Name        string
	Description string
	Disabled    bool
	Permissions []*Permission
}

func NewRole(name, description string) *Role {
	return &Role{Name: strings.TrimSpace(name), Description: strings.TrimSpace(description)}
}

func (r *Role) UpdateName(name string)        { r.Name = name }
func (r *Role) UpdateDescription(desc string) { r.Description = desc }

func (r *Role) UpdatePermission(permission *Permission, isSelected bool) bool {
	if isSelected {
		return r.addPermission(permission)
	}
	return r.removePermission(permission)
}

func (r *Role) addPermission(permission *Permission) bool {
	for _, existing := range r.Permissions {
		if existing.ID == permission.ID && permission.ID != 0 {
			return false
		}
		if existing.Code == permission.Code {
			return false
		}
	}
	r.Permissions = append(r.Permissions, permission)
	return true
}

func (r *Role) removePermission(permission *Permission) bool {
	for i, existing := range r.Permissions {
		if (existing.ID == permission.ID && permission.ID != 0) || existing.Code == permission.Code {
			r.Permissions = append(r.Permissions[:i], r.Permissions[i+1:]...)
			return true
		}
	}
	return false
}

func (r *Role) HasPermissionTo(code string) bool {
	for _, p := range r.Permissions {
		if p.HasCode(code) {
			return true
		}
	}
	return false
}

func (r *Role) DisableRole()     { r.Disabled = true }
func (r *Role) EnableRole()      { r.Disabled = false }
func (r *Role) IsDisabled() bool { return r.Disabled }

func (r *Role) ToData() userdata.RoleData {
	disabled := r.Disabled
	return userdata.RoleData{ID: core.Int64Ptr(r.ID), Name: r.Name, Description: r.Description, Disabled: &disabled}
}

// AppUser mirrors org.apache.fineract.useradministration.domain.AppUser.
type AppUser struct {
	ID                          int64
	Email                       string
	Username                    string
	Firstname                   string
	Lastname                    string
	Password                    string
	AccountNonExpired           bool
	AccountNonLocked            bool
	FailedLoginAttempts         int
	LoginRetryLimitEnabled      bool
	CredentialsNonExpired       bool
	Enabled                     bool
	FirstTimeLoginRemaining     bool
	Deleted                     bool
	OfficeID                    int64
	OfficeName                  string
	OfficeHierarchy             string
	StaffID                     *int64
	StaffDisplayName            *string
	StaffOrganisationalRoleEnum *int16
	LastTimePasswordUpdated     *time.Time
	PasswordNeverExpires        bool
	CannotChangePassword        *bool
	PasswordResetRequired       bool
	TemporaryPassword           *string
	TemporaryPasswordExpiryTime *time.Time
	IsPasswordResetEnabled      bool
	Roles                       []*Role
}

func (u *AppUser) IsSystemUser() bool { return u.Username == SystemUserName }
func (u *AppUser) IsDeleted() bool    { return u.Deleted }

func (u *AppUser) UpdatePassword(encodedPassword string) error {
	if u.CannotChangePassword != nil && *u.CannotChangePassword {
		return &core.NoAuthorizationException{Message: "Password of this user may not be modified"}
	}
	u.Password = encodedPassword
	u.clearTemporaryPassword()
	u.FirstTimeLoginRemaining = false
	today := core.Date(time.Now().UTC().Year(), time.Now().UTC().Month(), time.Now().UTC().Day())
	u.LastTimePasswordUpdated = &today
	return nil
}

func (u *AppUser) UpdateTemporaryPassword(encodedPassword string, expiryTime time.Time) {
	u.TemporaryPassword = &encodedPassword
	u.TemporaryPasswordExpiryTime = &expiryTime
}

func (u *AppUser) IsTemporaryPasswordExpired() bool {
	if u.TemporaryPasswordExpiryTime == nil {
		return false
	}
	return time.Now().UTC().After(*u.TemporaryPasswordExpiryTime)
}

func (u *AppUser) HasValidTemporaryPassword() bool {
	return u.TemporaryPassword != nil && strings.TrimSpace(*u.TemporaryPassword) != "" && !u.IsTemporaryPasswordExpired()
}

func (u *AppUser) ClearTemporaryPassword() { u.clearTemporaryPassword() }

func (u *AppUser) clearTemporaryPassword() {
	u.TemporaryPassword = nil
	u.TemporaryPasswordExpiryTime = nil
}

func (u *AppUser) UpdatePasswordResetRequired(required bool) { u.PasswordResetRequired = required }

func (u *AppUser) UpdatePasswordResetAllowed(allowed bool) {
	u.IsPasswordResetEnabled = allowed && !u.IsSystemUser() && (u.CannotChangePassword == nil || !*u.CannotChangePassword)
}

func (u *AppUser) ChangeOffice(officeID int64, officeName, hierarchy string) {
	u.OfficeID = officeID
	u.OfficeName = officeName
	u.OfficeHierarchy = hierarchy
}

func (u *AppUser) ChangeStaff(staffID *int64) { u.StaffID = staffID }

func (u *AppUser) UpdateRoles(allRoles []*Role) {
	if len(allRoles) > 0 {
		u.Roles = allRoles
	}
}

func (u *AppUser) UpdateUsername(username string) error {
	if u.IsSystemUser() {
		return &core.NoAuthorizationException{Message: "User name of current system user may not be modified"}
	}
	u.Username = username
	return nil
}

func (u *AppUser) UpdateFirstname(firstname string)  { u.Firstname = firstname }
func (u *AppUser) UpdateLastname(lastname string)    { u.Lastname = lastname }
func (u *AppUser) UpdateEmail(email string)          { u.Email = email }
func (u *AppUser) UpdatePasswordNeverExpires(v bool) { u.PasswordNeverExpires = v }

func (u *AppUser) Delete() error {
	if u.IsSystemUser() {
		return &core.NoAuthorizationException{Message: "User configured as the system user cannot be deleted"}
	}
	u.Deleted = true
	u.Enabled = false
	u.AccountNonExpired = false
	u.FirstTimeLoginRemaining = true
	u.Username = strconv.FormatInt(u.ID, 10) + "_DELETED_" + u.Username
	u.Roles = nil
	return nil
}

func (u *AppUser) RegisterFailedLoginAttempt(maxRetries int) {
	if !u.LoginRetryLimitEnabled {
		return
	}
	u.FailedLoginAttempts++
	if maxRetries > 0 && u.FailedLoginAttempts >= maxRetries {
		u.AccountNonLocked = false
	}
}

func (u *AppUser) ResetFailedLoginAttempts() { u.FailedLoginAttempts = 0 }

func (u *AppUser) UpdateLoginRetryLimitEnabled(enabled bool) {
	if strings.EqualFold(u.Username, SystemUserName) {
		enabled = false
	}
	u.LoginRetryLimitEnabled = enabled
	if !enabled {
		u.FailedLoginAttempts = 0
		u.AccountNonLocked = true
	}
}

func (u *AppUser) GetDisplayName() string {
	if u.StaffDisplayName != nil && strings.TrimSpace(*u.StaffDisplayName) != "" {
		return *u.StaffDisplayName
	}
	firstName := u.Firstname
	if strings.TrimSpace(u.Lastname) != "" {
		return firstName + " " + u.Lastname
	}
	return firstName
}

func (u *AppUser) PopulateGrantedAuthorities() []string {
	seen := map[string]bool{}
	var codes []string
	for _, role := range u.Roles {
		for _, p := range role.Permissions {
			if !seen[p.Code] {
				seen[p.Code] = true
				codes = append(codes, p.Code)
			}
		}
	}
	return codes
}

func (u *AppUser) HasAllFunctionsPermission() bool {
	for _, role := range u.Roles {
		if role.HasPermissionTo("ALL_FUNCTIONS") {
			return true
		}
	}
	return false
}

func (u *AppUser) HasPermissionTo(permissionCode string) bool {
	if u.HasAllFunctionsPermission() {
		return true
	}
	for _, role := range u.Roles {
		if role.HasPermissionTo(permissionCode) {
			return true
		}
	}
	return false
}

func (u *AppUser) HasSpecificPermissionTo(permissionCode string) bool {
	for _, role := range u.Roles {
		if role.HasPermissionTo(permissionCode) {
			return true
		}
	}
	return false
}

func (u *AppUser) HasAnyPermission(permissions ...string) bool {
	for _, p := range permissions {
		if u.HasPermissionTo(p) {
			return true
		}
	}
	return false
}

func (u *AppUser) ValidateHasReadPermission(resourceType string) error {
	return u.validateHasPermission("READ", resourceType)
}

func (u *AppUser) ValidateHasCreatePermission(resourceType string) error {
	return u.validateHasPermission("CREATE", resourceType)
}

func (u *AppUser) ValidateHasUpdatePermission(resourceType string) error {
	return u.validateHasPermission("UPDATE", resourceType)
}

func (u *AppUser) ValidateHasDeletePermission(resourceType string) error {
	return u.validateHasPermission("DELETE", resourceType)
}

func (u *AppUser) validateHasPermission(prefix, resourceType string) error {
	match := prefix + "_" + strings.ToUpper(resourceType)
	if u.HasAnyPermission("ALL_FUNCTIONS", "ALL_FUNCTIONS_READ", match) {
		return nil
	}
	return &core.NoAuthorizationException{
		Message: "User has no authority to " + prefix + " " + strings.ToLower(resourceType) + "s",
	}
}

func (u *AppUser) ValidateHasPermissionTo(function string) error {
	if !u.HasPermissionTo(function) {
		return &core.NoAuthorizationException{Message: "User has no authority to: " + function}
	}
	return nil
}

func (u *AppUser) ValidateHasReadPermissionForUser(targetUserID int64) error {
	if strings.EqualFold("USER", "USER") && targetUserID == u.ID {
		return nil
	}
	return u.ValidateHasReadPermission("USER")
}

// BuildAuthenticatedData converts AppUser into the AuthenticatedUserData shape.
func (u *AppUser) RoleDataList() []userdata.RoleData {
	roles := make([]userdata.RoleData, 0, len(u.Roles))
	for _, r := range u.Roles {
		roles = append(roles, r.ToData())
	}
	return roles
}

func (u *AppUser) HasValidTemporaryPasswordOrPassword(raw string, matches func(raw, encoded string) bool) bool {
	if matches(raw, u.Password) {
		return true
	}
	if u.HasValidTemporaryPassword() && u.TemporaryPassword != nil && matches(raw, *u.TemporaryPassword) {
		return true
	}
	return false
}
