package security

import (
	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// OrganisationalRoleOption mirrors StaffEnumerations.organisationalRole.
func OrganisationalRoleOption(id *int16) *core.EnumOptionData {
	if id == nil {
		return nil
	}
	switch *id {
	case 100:
		return &core.EnumOptionData{ID: 100, Code: "staffOrganisationalRoleType.programDirector", Value: "Program Director"}
	case 200:
		return &core.EnumOptionData{ID: 200, Code: "staffOrganisationalRoleType.branchManager", Value: "Branch Manager"}
	case 300:
		return &core.EnumOptionData{ID: 300, Code: "staffOrganisationalRoleType.coordinator", Value: "Field Officer Coordinator"}
	case 400:
		return &core.EnumOptionData{ID: 400, Code: "staffOrganisationalRoleType.fieldAgent", Value: "Field Officer"}
	default:
		return &core.EnumOptionData{ID: 0, Code: "staffOrganisationalRoleType.invalid", Value: "Invalid"}
	}
}

// AuthenticatedUserData mirrors org.apache.fineract.infrastructure.security.data.AuthenticatedUserData.
// AccessToken/TokenType/ExpiresIn are additions for the microservice bearer token contract.
type AuthenticatedUserData struct {
	Username                       string               `json:"username,omitempty"`
	UserID                         *int64               `json:"userId,omitempty"`
	Base64EncodedAuthenticationKey string               `json:"base64EncodedAuthenticationKey,omitempty"`
	Authenticated                  bool                 `json:"authenticated"`
	OfficeID                       *int64               `json:"officeId,omitempty"`
	OfficeName                     string               `json:"officeName,omitempty"`
	StaffID                        *int64               `json:"staffId,omitempty"`
	StaffDisplayName               string               `json:"staffDisplayName,omitempty"`
	OrganisationalRole             *core.EnumOptionData `json:"organisationalRole,omitempty"`
	Roles                          []string             `json:"roles,omitempty"`
	OfficeHierarchy                string               `json:"-"`

	Permissions                       []string `json:"permissions,omitempty"`
	ShouldRenewPassword               bool     `json:"shouldRenewPassword"`
	IsTwoFactorAuthenticationRequired bool     `json:"isTwoFactorAuthenticationRequired"`

	AccessToken string `json:"access_token,omitempty"`
	TokenType   string `json:"token_type,omitempty"`
	ExpiresIn   int64  `json:"expires_in,omitempty"`
}

// PasswordResetRequiredException mirrors
// org.apache.fineract.infrastructure.security.exception.PasswordResetRequiredException.
type PasswordResetRequiredException struct {
	AuthenticatedUserData *AuthenticatedUserData
}

func (e *PasswordResetRequiredException) Error() string { return "Password reset required" }

// NewUnAuthenticatedUserException mirrors Java's UnAuthenticatedUserException factory.
func NewUnAuthenticatedUserException() *core.UnAuthenticatedUserException {
	return &core.UnAuthenticatedUserException{}
}

// NewPasswordResetRequiredException wraps partial authenticated user data.
func NewPasswordResetRequiredException(data *AuthenticatedUserData) *PasswordResetRequiredException {
	return &PasswordResetRequiredException{AuthenticatedUserData: data}
}
