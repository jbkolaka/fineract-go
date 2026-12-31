// Package data holds the Go translation of org.apache.fineract.useradministration.data.
package data

import (
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// RoleData mirrors org.apache.fineract.useradministration.data.RoleData.
type RoleData struct {
	ID          *int64 `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Disabled    *bool  `json:"disabled,omitempty"`
}

// PermissionData mirrors org.apache.fineract.useradministration.data.PermissionData.
type PermissionData struct {
	ID                  *int64 `json:"id,omitempty"`
	Grouping            string `json:"grouping,omitempty"`
	Code                string `json:"code,omitempty"`
	EntityName          string `json:"entityName,omitempty"`
	ActionName          string `json:"actionName,omitempty"`
	CanMakerChecker     bool   `json:"canMakerChecker,omitempty"`
	MakerCheckerEnabled *bool  `json:"makerCheckerEnabled,omitempty"`
	Selected            *bool  `json:"selected,omitempty"`
}

// RolePermissionsData mirrors org.apache.fineract.useradministration.data.RolePermissionsData.
type RolePermissionsData struct {
	ID                  *int64           `json:"id,omitempty"`
	Name                string           `json:"name,omitempty"`
	Description         string           `json:"description,omitempty"`
	Disabled            *bool            `json:"disabled,omitempty"`
	PermissionUsageData []PermissionData `json:"permissionUsageData,omitempty"`
}

// OfficeData is the dropdown office option used by AppUserData.allowedOffices.
type OfficeData struct {
	ID            *int64 `json:"id,omitempty"`
	Name          string `json:"name,omitempty"`
	NameDecorated string `json:"nameDecorated,omitempty"`
}

// StaffData mirrors org.apache.fineract.organisation.staff.data.StaffData fields used by AppUserData.
type StaffData struct {
	ID            *int64     `json:"id,omitempty"`
	OfficeID      *int64     `json:"officeId,omitempty"`
	OfficeName    string     `json:"officeName,omitempty"`
	Firstname     string     `json:"firstname,omitempty"`
	Lastname      string     `json:"lastname,omitempty"`
	DisplayName   string     `json:"displayName,omitempty"`
	IsLoanOfficer *bool      `json:"isLoanOfficer,omitempty"`
	ExternalID    string     `json:"externalId,omitempty"`
	MobileNo      string     `json:"mobileNo,omitempty"`
	IsActive      *bool      `json:"isActive,omitempty"`
	JoiningDate   *time.Time `json:"joiningDate,omitempty"`
}

// AppUserData mirrors org.apache.fineract.useradministration.data.AppUserData.
type AppUserData struct {
	ID                          *int64 `json:"id,omitempty"`
	Username                    string `json:"username,omitempty"`
	OfficeID                    *int64 `json:"officeId,omitempty"`
	OfficeName                  string `json:"officeName,omitempty"`
	Firstname                   string `json:"firstname,omitempty"`
	Lastname                    string `json:"lastname,omitempty"`
	Email                       string `json:"email,omitempty"`
	PasswordNeverExpires        *bool  `json:"passwordNeverExpires,omitempty"`
	IsLoginRetriesEnabled       *bool  `json:"isLoginRetriesEnabled,omitempty"`
	IsPasswordResetAllowed      *bool  `json:"isPasswordResetAllowed,omitempty"`
	StaffDisplayName            string `json:"staffDisplayName,omitempty"`
	StaffOrganisationalRoleEnum *int16 `json:"staffOrganisationalRoleEnum,omitempty"`

	// import fields
	Roles               []int64 `json:"roles,omitempty"`
	SendPasswordToEmail *bool   `json:"sendPasswordToEmail,omitempty"`
	StaffID             *int64  `json:"staffId,omitempty"`

	AllowedOffices []OfficeData `json:"allowedOffices,omitempty"`
	AvailableRoles []RoleData   `json:"availableRoles,omitempty"`
	SelectedRoles  []RoleData   `json:"selectedRoles,omitempty"`
	Staff          *StaffData   `json:"staff,omitempty"`
}

// RoleOption mirrors the role info in AuthenticatedUserData (RoleData).
func RoleFromDB(id int64, name, description string, disabled bool) RoleData {
	d := disabled
	return RoleData{ID: core.Int64Ptr(id), Name: name, Description: description, Disabled: &d}
}

// BoolPtr is a small helper for optional booleans.
func BoolPtr(v bool) *bool { return &v }
