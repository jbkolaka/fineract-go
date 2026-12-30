package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// AccessTokenData mirrors org.apache.fineract.infrastructure.security.data.AuthenticatedUserData
// plus the expiry needed by a stateless bearer token issued by identity-access.
type AccessTokenData struct {
	Username        string   `json:"username"`
	UserID          int64    `json:"userId"`
	OfficeID        int64    `json:"officeId"`
	OfficeName      string   `json:"officeName,omitempty"`
	OfficeHierarchy string   `json:"officeHierarchy,omitempty"`
	StaffID         *int64   `json:"staffId,omitempty"`
	Permissions     []string `json:"permissions"`
	Roles           []string `json:"roles,omitempty"`
	Authenticated   bool     `json:"authenticated"`
	ExpiresAt       int64    `json:"exp,omitempty"`
}

// SignAccessToken produces an HS256 signed bearer token. identity-access issues these
// after authenticating an AppUser (POST /v1/authentication); other services verify them.
func SignAccessToken(data AccessTokenData, secret []byte) (string, error) {
	if len(secret) == 0 {
		return "", errors.New("empty token signing secret")
	}
	header, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	unsigned := enc.EncodeToString(header) + "." + enc.EncodeToString(payload)
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(unsigned))
	return unsigned + "." + enc.EncodeToString(mac.Sum(nil)), nil
}

// VerifyAccessToken validates the signature and expiry of a token issued by identity-access.
func VerifyAccessToken(token string, secret []byte) (*AccessTokenData, error) {
	if len(secret) == 0 {
		return nil, errors.New("empty token signing secret")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, &core.UnAuthenticatedUserException{}
	}
	enc := base64.RawURLEncoding
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(parts[0] + "." + parts[1]))
	sig, err := enc.DecodeString(parts[2])
	if err != nil || !hmac.Equal(sig, mac.Sum(nil)) {
		return nil, &core.UnAuthenticatedUserException{}
	}
	headerBytes, err := enc.DecodeString(parts[0])
	if err != nil {
		return nil, &core.UnAuthenticatedUserException{}
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil || header.Alg != "HS256" {
		return nil, &core.UnAuthenticatedUserException{}
	}
	payloadBytes, err := enc.DecodeString(parts[1])
	if err != nil {
		return nil, &core.UnAuthenticatedUserException{}
	}
	var data AccessTokenData
	if err := json.Unmarshal(payloadBytes, &data); err != nil {
		return nil, &core.UnAuthenticatedUserException{}
	}
	if !data.Authenticated {
		return nil, &core.UnAuthenticatedUserException{}
	}
	if data.ExpiresAt != 0 && time.Now().Unix() >= data.ExpiresAt {
		return nil, &core.UnAuthenticatedUserException{}
	}
	return &data, nil
}

// AuthenticatedUser mirrors org.apache.fineract.useradministration.domain.AppUser's
// permission and office-scope checks using the roles/permissions carried in the token.
type AuthenticatedUser struct {
	Data AccessTokenData
}

func (u AuthenticatedUser) HasPermissionTo(code string) bool {
	for _, p := range u.Data.Permissions {
		if p == "ALL_FUNCTIONS" || p == code {
			return true
		}
	}
	return false
}

func (u AuthenticatedUser) HasAnyPermission(codes ...string) bool {
	for _, c := range codes {
		if u.HasPermissionTo(c) {
			return true
		}
	}
	return false
}

// ValidateHasReadPermission mirrors AppUser.validateHasReadPermission(resourceType).
func (u AuthenticatedUser) ValidateHasReadPermission(resourceType string) error {
	return u.validateHasPermission("READ", resourceType)
}

func (u AuthenticatedUser) ValidateHasCreatePermission(resourceType string) error {
	return u.validateHasPermission("CREATE", resourceType)
}

func (u AuthenticatedUser) ValidateHasUpdatePermission(resourceType string) error {
	return u.validateHasPermission("UPDATE", resourceType)
}

func (u AuthenticatedUser) ValidateHasDeletePermission(resourceType string) error {
	return u.validateHasPermission("DELETE", resourceType)
}

func (u AuthenticatedUser) validateHasPermission(prefix, resourceType string) error {
	match := prefix + "_" + strings.ToUpper(resourceType)
	if u.HasAnyPermission("ALL_FUNCTIONS", match) || (prefix == "READ" && u.HasPermissionTo("ALL_FUNCTIONS_READ")) {
		return nil
	}
	return &core.NoAuthorizationException{
		Message: fmt.Sprintf("User has no authority to %s %ss", prefix, strings.ToLower(resourceType)),
	}
}

// ValidateHasPermissionTo mirrors AppUser.validateHasPermissionTo(function).
func (u AuthenticatedUser) ValidateHasPermissionTo(function string) error {
	if !u.HasPermissionTo(function) {
		return &core.NoAuthorizationException{Message: "User has no authority to: " + function}
	}
	return nil
}

// ValidateAccessRights mirrors SpringSecurityPlatformSecurityContext.validateAccessRights.
func (u AuthenticatedUser) ValidateAccessRights(resourceOfficeHierarchy string) error {
	if !strings.HasPrefix(resourceOfficeHierarchy, u.Data.OfficeHierarchy) {
		return &core.NoAuthorizationException{Message: "The user doesn't have enough permissions to access the resource."}
	}
	return nil
}

// PlatformSecurityContext mirrors org.apache.fineract.infrastructure.security.service.PlatformSecurityContext.
type PlatformSecurityContext struct {
	secret []byte
}

func NewPlatformSecurityContext(secret []byte) *PlatformSecurityContext {
	return &PlatformSecurityContext{secret: secret}
}

func (c *PlatformSecurityContext) AuthenticatedUser(token string) (*AuthenticatedUser, error) {
	token = strings.TrimSpace(strings.TrimPrefix(token, "Bearer "))
	data, err := VerifyAccessToken(token, c.secret)
	if err != nil {
		return nil, err
	}
	return &AuthenticatedUser{Data: *data}, nil
}
