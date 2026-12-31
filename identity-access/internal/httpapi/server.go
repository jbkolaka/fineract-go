package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/httpkit"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/identity-access/internal/config"
	idsec "github.com/jbkolaka/fineract-go/identity-access/internal/infrastructure/security"
	secservice "github.com/jbkolaka/fineract-go/identity-access/pkg/infrastructure/security/service"
	"github.com/jbkolaka/fineract-go/identity-access/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/identity-access/internal/useradministration/service"
)

const maxRequestBody = 1 << 20

type Server struct {
	cfg               config.Config
	store             *postgres.Store
	userService       *service.AppUserService
	roleService       *service.RoleService
	permissionService *service.PermissionService
	passwordPrefs     *service.PasswordPreferencesService
	twoFactorService  *secservice.TwoFactorService
	refreshTokens     *secservice.RefreshTokenService
	security          *security.PlatformSecurityContext
	tokenSecret       []byte
	tokenTTL          time.Duration
}

func New(cfg config.Config, store *postgres.Store) *Server {
	userService := service.NewAppUserService(store, cfg.MaxLoginRetries, cfg.ForceResetOnFirstLogin)
	return &Server{
		cfg:               cfg,
		store:             store,
		userService:       userService,
		roleService:       service.NewRoleService(store),
		permissionService: service.NewPermissionService(store),
		passwordPrefs:     service.NewPasswordPreferencesService(store),
		twoFactorService:  secservice.NewTwoFactorService(store, "Fineract"),
		refreshTokens:     secservice.NewRefreshTokenService(store, 7*24*time.Hour),
		security:          security.NewPlatformSecurityContext([]byte(cfg.TokenSecret)),
		tokenSecret:       []byte(cfg.TokenSecret),
		tokenTTL:          cfg.AccessTokenTTL,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("GET /readyz", s.readyz)

	mux.HandleFunc("POST /v1/authentication", s.authenticate)

	// Users
	mux.HandleFunc("GET /v1/users", s.withAuth(s.retrieveUsers))
	mux.HandleFunc("GET /v1/users/template", s.withAuth(s.retrieveNewUserDetails))
	mux.HandleFunc("GET /v1/users/{userId}", s.withAuth(s.retrieveUser))
	mux.HandleFunc("POST /v1/users", s.withAuth(s.createUser))
	mux.HandleFunc("PUT /v1/users/{userId}", s.withAuth(s.updateUser))
	mux.HandleFunc("DELETE /v1/users/{userId}", s.withAuth(s.deleteUser))
	mux.HandleFunc("POST /v1/users/{userId}/pwd", s.withAuth(s.changeUserPassword))

	// Roles
	mux.HandleFunc("GET /v1/roles", s.withAuth(s.retrieveRoles))
	mux.HandleFunc("POST /v1/roles", s.withAuth(s.createRole))
	mux.HandleFunc("GET /v1/roles/{roleId}", s.withAuth(s.retrieveRole))
	mux.HandleFunc("PUT /v1/roles/{roleId}", s.withAuth(s.updateRole))
	mux.HandleFunc("DELETE /v1/roles/{roleId}", s.withAuth(s.deleteRole))
	mux.HandleFunc("GET /v1/roles/{roleId}/permissions", s.withAuth(s.retrieveRolePermissions))
	mux.HandleFunc("PUT /v1/roles/{roleId}/permissions", s.withAuth(s.updateRolePermissions))
	mux.HandleFunc("POST /v1/roles/{roleId}", s.withAuth(s.roleCommand))

	// Permissions
	mux.HandleFunc("GET /v1/permissions", s.withAuth(s.retrievePermissions))
	mux.HandleFunc("PUT /v1/permissions", s.withAuth(s.updateMakerCheckerPermissions))

	// Password Preferences
	mux.HandleFunc("GET /v1/passwordpreferences", s.withAuth(s.retrievePasswordPreference))
	mux.HandleFunc("GET /v1/passwordpreferences/template", s.withAuth(s.retrievePasswordPreferenceTemplate))
	mux.HandleFunc("PUT /v1/passwordpreferences", s.withAuth(s.updatePasswordPreference))

	// Two-factor authentication (TOTP)
	mux.HandleFunc("POST /v1/twofactor/setup", s.withAuth(s.setupTwoFactor))
	mux.HandleFunc("POST /v1/twofactor/verify", s.withAuth(s.verifyTwoFactor))
	mux.HandleFunc("POST /v1/twofactor/disable", s.withAuth(s.disableTwoFactor))

	// Token refresh & revocation
	mux.HandleFunc("POST /v1/authentication/refresh", s.refreshAuthToken)
	mux.HandleFunc("POST /v1/authentication/logout", s.logoutAuthToken)

	return httpkit.RecoverMiddleware(httpkit.ContextMiddleware(mux))
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Pool.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) authenticate(w http.ResponseWriter, r *http.Request) {
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	username := cmd.ExtractString("username")
	password := cmd.ExtractString("password")
	if strings.TrimSpace(username) == "" || password == "" {
		s.writeError(w, r, &core.UnAuthenticatedUserException{})
		return
	}
	data, err := s.userService.Authenticate(r.Context(), username, password)
	if err != nil {
		if pre, ok := err.(*idsec.PasswordResetRequiredException); ok && pre.AuthenticatedUserData != nil {
			writeJSON(w, http.StatusForbidden, pre.AuthenticatedUserData)
			return
		}
		s.writeError(w, r, err)
		return
	}
	// Enforce 2FA TOTP when enabled for this user
	if _, tfErr := s.twoFactorService.VerifyIfEnabled(r.Context(), int64OrZero(data.UserID), cmd.ExtractString("totpCode")); tfErr != nil {
		s.writeError(w, r, tfErr)
		return
	}
	// issue access token (+ optional opaque refresh token)
	now := time.Now()
	data.AccessToken, _ = security.SignAccessToken(security.AccessTokenData{
		Username: data.Username, UserID: int64OrZero(data.UserID), OfficeID: int64OrZero(data.OfficeID),
		OfficeName: data.OfficeName, OfficeHierarchy: data.OfficeHierarchy, StaffID: data.StaffID,
		Permissions: data.Permissions, Roles: data.Roles, Authenticated: true,
		ExpiresAt: now.Add(s.tokenTTL).Unix(),
	}, s.tokenSecret)
	data.TokenType = "Bearer"
	data.ExpiresIn = int64(s.tokenTTL.Seconds())
	if refreshRaw, refreshExp, rErr := s.refreshTokens.Issue(r.Context(), int64OrZero(data.UserID)); rErr == nil {
		writeJSON(w, http.StatusOK, struct {
			*idsec.AuthenticatedUserData
			RefreshToken          string `json:"refreshToken,omitempty"`
			RefreshTokenExpiresAt string `json:"refreshTokenExpiresAt,omitempty"`
		}{
			AuthenticatedUserData: data,
			RefreshToken:          refreshRaw,
			RefreshTokenExpiresAt: refreshExp.UTC().Format(time.RFC3339),
		})
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func int64OrZero(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

// ---- users ----
func (s *Server) retrieveUsers(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	items, err := s.userService.RetrieveAllUsers(r.Context(), user)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) retrieveUser(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "userId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	template, _ := queryBool(r, "template")
	data, err := s.userService.RetrieveUser(r.Context(), user, id, template)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func (s *Server) retrieveNewUserDetails(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	data, err := s.userService.RetrieveNewUserDetails(r.Context(), user)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.userService.CreateUser(r.Context(), user, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "userId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.userService.UpdateUser(r.Context(), user, id, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "userId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.userService.DeleteUser(r.Context(), user, id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) changeUserPassword(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "userId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.userService.ChangeUserPassword(r.Context(), user, id, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// ---- roles ----
func (s *Server) retrieveRoles(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	items, err := s.roleService.RetrieveAllRoles(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) retrieveRole(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "roleId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	data, err := s.roleService.RetrieveRole(r.Context(), user, id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func (s *Server) createRole(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.roleService.CreateRole(r.Context(), user, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) updateRole(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "roleId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.roleService.UpdateRole(r.Context(), user, id, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) deleteRole(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "roleId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.roleService.DeleteRole(r.Context(), user, id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) retrieveRolePermissions(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "roleId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	data, err := s.roleService.RetrieveRolePermissions(r.Context(), user, id)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func (s *Server) updateRolePermissions(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "roleId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.roleService.UpdateRolePermissions(r.Context(), user, id, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) roleCommand(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	id, err := pathInt64(r, "roleId")
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	command := strings.TrimSpace(r.URL.Query().Get("command"))
	cmd, _ := readJsonCommand(r)
	if cmd == nil {
		cmd = &core.JsonCommand{Value: map[string]any{}}
	}
	var res *core.CommandProcessingResult
	switch {
	case strings.EqualFold(command, "enable"):
		res, err = s.roleService.EnableRole(r.Context(), user, id)
	case strings.EqualFold(command, "disable"):
		res, err = s.roleService.DisableRole(r.Context(), user, id)
	default:
		err = &core.UnrecognizedQueryParamException{Key: "command", Value: command, SupportedValues: []any{"enable", "disable"}}
	}
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	_ = cmd
	writeJSON(w, http.StatusOK, res)
}

// ---- permissions ----
func (s *Server) retrievePermissions(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	makerCheckerable, _ := queryBool(r, "makerCheckerable")
	items, err := s.permissionService.RetrieveAllPermissions(r.Context(), makerCheckerable)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) updateMakerCheckerPermissions(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	res, err := s.permissionService.UpdateMakerCheckerPermissions(r.Context(), user, cmd)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// ---- password preferences ----
func (s *Server) retrievePasswordPreference(w http.ResponseWriter, r *http.Request, _ *security.AuthenticatedUser) {
	data, err := s.passwordPrefs.RetrieveActivePolicy(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func (s *Server) retrievePasswordPreferenceTemplate(w http.ResponseWriter, r *http.Request, _ *security.AuthenticatedUser) {
	data, err := s.passwordPrefs.RetrieveAllPolicies(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func (s *Server) updatePasswordPreference(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	policyID := cmd.ExtractLong("validationPolicyId")
	if policyID == nil || *policyID <= 0 {
		s.writeError(w, r, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.password.policy.required", "validationPolicyId is required.", "validationPolicyId"),
		}})
		return
	}
	res, err := s.passwordPrefs.UpdateActivePolicy(r.Context(), user, int32(*policyID))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// ---- two-factor authentication (TOTP) ----
func (s *Server) setupTwoFactor(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	resp, err := s.twoFactorService.Setup(r.Context(), user.Data.UserID, user.Data.Username)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) verifyTwoFactor(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if err := s.twoFactorService.VerifyAndEnable(r.Context(), user.Data.UserID, cmd.ExtractString("code")); err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": true})
}

func (s *Server) disableTwoFactor(w http.ResponseWriter, r *http.Request, user *security.AuthenticatedUser) {
	if err := s.twoFactorService.Disable(r.Context(), user.Data.UserID); err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": false})
}

// ---- refresh token & logout ----
func (s *Server) refreshAuthToken(w http.ResponseWriter, r *http.Request) {
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	raw := strings.TrimSpace(cmd.ExtractString("refreshToken"))
	if raw == "" {
		s.writeError(w, r, &core.UnAuthenticatedUserException{})
		return
	}
	userID, nextRefresh, refreshExp, err := s.refreshTokens.Rotate(r.Context(), raw)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	userData, err := s.userService.RetrieveAuthenticatedUserByID(r.Context(), userID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	now := time.Now()
	accessToken, err := security.SignAccessToken(security.AccessTokenData{
		Username: userData.Username, UserID: int64OrZero(userData.UserID), OfficeID: int64OrZero(userData.OfficeID),
		OfficeName: userData.OfficeName, OfficeHierarchy: userData.OfficeHierarchy, StaffID: userData.StaffID,
		Permissions: userData.Permissions, Roles: userData.Roles, Authenticated: true,
		ExpiresAt: now.Add(s.tokenTTL).Unix(),
	}, s.tokenSecret)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token":         accessToken,
		"token_type":           "Bearer",
		"expires_in":           int64(s.tokenTTL.Seconds()),
		"refreshToken":         nextRefresh,
		"refreshTokenExpiresAt": refreshExp.UTC().Format(time.RFC3339),
	})
}

func (s *Server) logoutAuthToken(w http.ResponseWriter, r *http.Request) {
	cmd, err := readJsonCommand(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	raw := strings.TrimSpace(cmd.ExtractString("refreshToken"))
	if raw != "" {
		if err := s.refreshTokens.Revoke(r.Context(), raw); err != nil {
			s.writeError(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "logged_out"})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if body == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(body)
}

func (s *Server) writeError(w http.ResponseWriter, r *http.Request, err error) {
	if err == nil {
		err = errors.New("unknown error")
	}
	if he, ok := errorsAsHTTPError(err); ok {
		status := he.Status()
		resp := he.GlobalErrorResponse()
		if status == 0 {
			status = resp.Status()
		}
		if status == 0 {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, resp)
		return
	}
	slog.Error("unhandled request error", "method", r.Method, "path", r.URL.Path, "error", err)
	writeJSON(w, http.StatusInternalServerError, core.NewGlobalErrorResponse(http.StatusInternalServerError,
		"error.msg.internal.server.error", "Internal server error", "Internal server error", nil))
}

func readJsonCommand(r *http.Request) (*core.JsonCommand, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBody+1))
	if err != nil {
		return nil, &core.InvalidJsonException{}
	}
	if len(body) > maxRequestBody {
		return nil, &core.InvalidJsonException{}
	}
	return core.NewJsonCommand(string(body))
}

func pathInt64(r *http.Request, name string) (int64, error) {
	raw := r.PathValue(name)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterErrorWithValue("validation.msg.invalid.number", "The parameter `"+name+"` is not a valid number.", name, raw),
		}}
	}
	return id, nil
}

func queryBool(r *http.Request, name string) (bool, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return false, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterErrorWithValue("validation.msg.invalid.boolean", "The parameter `"+name+"` is not a valid boolean.", name, raw),
		}}
	}
	return v, nil
}
