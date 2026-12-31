package service

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	sec "github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/identity-access/internal/store/postgres"
	userdata "github.com/jbkolaka/fineract-go/identity-access/internal/useradministration/data"
	"github.com/jbkolaka/fineract-go/identity-access/internal/useradministration/domain"
	"github.com/jbkolaka/fineract-go/identity-access/internal/useradministration/exception"
)

type RoleService struct {
	store     *postgres.Store
	validator *RoleDataValidator
}

func NewRoleService(store *postgres.Store) *RoleService {
	return &RoleService{store: store, validator: NewRoleDataValidator()}
}

func (s *RoleService) q() *postgres.Queries {
	return s.store.Query
}

func (s *RoleService) hasAllFunctions(auth *sec.AuthenticatedUser) bool {
	for _, p := range auth.Data.Permissions {
		if p == "ALL_FUNCTIONS" {
			return true
		}
	}
	return false
}

func (s *RoleService) RetrieveAllRoles(ctx context.Context) ([]userdata.RoleData, error) {
	q := s.q()
	rows, err := q.ListRoles(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]userdata.RoleData, 0, len(rows))
	for _, r := range rows {
		out = append(out, userdata.RoleFromDB(r.ID, r.Name, r.Description, r.IsDisabled))
	}
	return out, nil
}

func (s *RoleService) RetrieveRole(ctx context.Context, auth *sec.AuthenticatedUser, roleID int64) (*userdata.RoleData, error) {
	q := s.q()
	row, err := q.GetRoleByID(ctx, roleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.NewRoleNotFoundException(roleID)
		}
		return nil, err
	}
	data := userdata.RoleFromDB(row.ID, row.Name, row.Description, row.IsDisabled)
	return &data, nil
}

func (s *RoleService) CreateRole(ctx context.Context, auth *sec.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := s.validator.ValidateForCreate(cmd); err != nil {
		return nil, err
	}
	q := s.q()
	role := &domain.Role{Name: cmd.ExtractString("name"), Description: cmd.ExtractString("description")}
	id, err := q.CreateRole(ctx, postgres.CreateRoleParams{Name: role.Name, Description: role.Description})
	if err != nil {
		if strings.Contains(err.Error(), "unq_name") {
			return nil, &core.PlatformDataIntegrityException{GlobalisationMessageCode: "error.msg.role.duplicate.name",
				DefaultUserMessage: "Role with name " + role.Name + " already exists."}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *RoleService) UpdateRole(ctx context.Context, auth *sec.AuthenticatedUser, roleID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := s.validator.ValidateForUpdate(cmd); err != nil {
		return nil, err
	}
	q := s.q()
	row, err := q.GetRoleByID(ctx, roleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.NewRoleNotFoundException(roleID)
		}
		return nil, err
	}
	// validateMayManage: role with ALL_FUNCTIONS requires caller ALL_FUNCTIONS
	codes, err := q.ListRolePermissionCodes(ctx, roleID)
	if err != nil {
		return nil, err
	}
	hasAll := false
	for _, c := range codes {
		if c == "ALL_FUNCTIONS" {
			hasAll = true
		}
	}
	if hasAll && !s.hasAllFunctions(auth) {
		return nil, &core.NoAuthorizationException{Message: "You are not allowed to manage this role."}
	}
	changes := map[string]any{}
	if cmd.HasParameter("name") {
		newName := cmd.ExtractString("name")
		if newName != row.Name {
			changes["name"] = newName
			row.Name = newName
		}
	}
	if cmd.HasParameter("description") {
		newDesc := cmd.ExtractString("description")
		if newDesc != row.Description {
			changes["description"] = newDesc
			row.Description = newDesc
		}
	}
	if len(changes) == 0 {
		return &core.CommandProcessingResult{ResourceID: &roleID, Changes: changes}, nil
	}
	if err := q.UpdateRole(ctx, postgres.UpdateRoleParams{ID: roleID, Name: row.Name, Description: row.Description}); err != nil {
		if strings.Contains(err.Error(), "unq_name") {
			return nil, &core.PlatformDataIntegrityException{GlobalisationMessageCode: "error.msg.role.duplicate.name",
				DefaultUserMessage: "Role with name " + row.Name + " already exists."}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &roleID, Changes: changes}, nil
}

func (s *RoleService) RetrieveRolePermissions(ctx context.Context, auth *sec.AuthenticatedUser, roleID int64) (*userdata.RolePermissionsData, error) {
	q := s.q()
	row, err := q.GetRoleByID(ctx, roleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.NewRoleNotFoundException(roleID)
		}
		return nil, err
	}
	permissions, err := q.ListPermissionUsageForRole(ctx, roleID)
	if err != nil {
		return nil, err
	}
	data := &userdata.RolePermissionsData{
		ID:          core.Int64Ptr(row.ID),
		Name:        row.Name,
		Description: row.Description,
		Disabled:    &row.IsDisabled,
	}
	perms := make([]userdata.PermissionData, 0, len(permissions))
	for _, p := range permissions {
		perms = append(perms, userdata.PermissionData{
			ID:              core.Int64Ptr(p.ID),
			Code:            p.Code,
			Grouping:        textValue(p.Grouping),
			EntityName:      textValue(p.EntityName),
			ActionName:      textValue(p.ActionName),
			CanMakerChecker: p.CanMakerChecker,
			Selected:        userdata.BoolPtr(p.Selected.(bool)),
		})
	}
	data.PermissionUsageData = perms
	return data, nil
}

func (s *RoleService) UpdateRolePermissions(ctx context.Context, auth *sec.AuthenticatedUser, roleID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := cmd.CheckForUnsupportedParameters(map[string]bool{"permissions": true}); err != nil {
		return nil, err
	}
	q := s.q()
	row, err := q.GetRoleByID(ctx, roleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.NewRoleNotFoundException(roleID)
		}
		return nil, err
	}
	_ = row
	// validateMayManage
	codes, err := q.ListRolePermissionCodes(ctx, roleID)
	if err != nil {
		return nil, err
	}
	hasAll := false
	for _, c := range codes {
		if c == "ALL_FUNCTIONS" {
			hasAll = true
		}
	}
	if hasAll && !s.hasAllFunctions(auth) {
		return nil, &core.NoAuthorizationException{Message: "You are not allowed to manage this role."}
	}
	// parse permissions
	raw, _ := cmd.Value["permissions"].(map[string]any)
	if raw == nil {
		return nil, &core.InvalidJsonException{}
	}
	// load all permissions
	allPerms, err := q.ListPermissions(ctx)
	if err != nil {
		return nil, err
	}
	byCode := map[string]postgres.ListPermissionsRow{}
	byLower := map[string]postgres.ListPermissionsRow{}
	for _, p := range allPerms {
		byCode[p.Code] = p
		byLower[strings.ToLower(p.Code)] = p
	}
	// current selections
	currentRows, err := q.ListPermissionUsageForRole(ctx, roleID)
	if err != nil {
		return nil, err
	}
	current := map[int64]bool{}
	for _, p := range currentRows {
		if p.Selected.(bool) {
			current[p.ID] = true
		}
	}
	changes := map[string]any{}
	// validateMayGrant + apply
	selectedSet := map[int64]bool{}
	for code, val := range raw {
		bv, ok := val.(bool)
		if !ok {
			continue
		}
		p, ok := byCode[code]
		if !ok {
			p, ok = byLower[strings.ToLower(code)]
		}
		if !ok {
			return nil, exception.NewPermissionNotFoundException(code)
		}
		// validateMayGrant
		if bv {
			if strings.HasPrefix(code, "READ_") {
				if !s.hasAllFunctions(auth) && !auth.HasPermissionTo(code) {
					// READ_* needs READ_* or ALL_FUNCTIONS_READ
					if !auth.HasPermissionTo("ALL_FUNCTIONS_READ") && !auth.HasPermissionTo(code) {
						return nil, &core.NoAuthorizationException{Message: "You are not allowed to grant " + code}
					}
				}
			} else {
				if !auth.HasPermissionTo(code) && !s.hasAllFunctions(auth) {
					return nil, &core.NoAuthorizationException{Message: "You are not allowed to grant " + code}
				}
			}
		}
		if bv {
			selectedSet[p.ID] = true
		}
		_ = changes
	}
	// replace selections
	if err := q.DeleteRolePermissions(ctx, roleID); err != nil {
		return nil, err
	}
	for _, p := range allPerms {
		if selectedSet[p.ID] {
			if err := q.CreateRolePermission(ctx, postgres.CreateRolePermissionParams{RoleID: roleID, PermissionID: p.ID}); err != nil {
				return nil, err
			}
		}
	}
	changes["permissions"] = raw
	return &core.CommandProcessingResult{ResourceID: &roleID, Changes: changes}, nil
}

func (s *RoleService) DeleteRole(ctx context.Context, auth *sec.AuthenticatedUser, roleID int64) (*core.CommandProcessingResult, error) {
	q := s.q()
	row, err := q.GetRoleByID(ctx, roleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.NewRoleNotFoundException(roleID)
		}
		return nil, err
	}
	// validateMayManage
	codes, _ := q.ListRolePermissionCodes(ctx, roleID)
	hasAll := false
	for _, c := range codes {
		if c == "ALL_FUNCTIONS" {
			hasAll = true
		}
	}
	if hasAll && !s.hasAllFunctions(auth) {
		return nil, &core.NoAuthorizationException{Message: "You are not allowed to manage this role."}
	}
	count, err := q.CountRoleAssociatedWithUsers(ctx, roleID)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.NewRoleAssociatedException("error.msg.role.associated.with.users.deleted",
			"Role is associated with users. It cannot be deleted.")
	}
	if err := q.DeleteRole(ctx, roleID); err != nil {
		return nil, err
	}
	_ = row
	return &core.CommandProcessingResult{ResourceID: &roleID}, nil
}

func (s *RoleService) EnableRole(ctx context.Context, auth *sec.AuthenticatedUser, roleID int64) (*core.CommandProcessingResult, error) {
	q := s.q()
	row, err := q.GetRoleByID(ctx, roleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.NewRoleNotFoundException(roleID)
		}
		return nil, err
	}
	codes, _ := q.ListRolePermissionCodes(ctx, roleID)
	hasAll := false
	for _, c := range codes {
		if c == "ALL_FUNCTIONS" {
			hasAll = true
		}
	}
	if hasAll && !s.hasAllFunctions(auth) {
		return nil, &core.NoAuthorizationException{Message: "You are not allowed to manage this role."}
	}
	if err := q.SetRoleDisabled(ctx, postgres.SetRoleDisabledParams{ID: roleID, IsDisabled: false}); err != nil {
		return nil, err
	}
	_ = row
	return &core.CommandProcessingResult{ResourceID: &roleID, Changes: map[string]any{"disabled": false}}, nil
}

func (s *RoleService) DisableRole(ctx context.Context, auth *sec.AuthenticatedUser, roleID int64) (*core.CommandProcessingResult, error) {
	q := s.q()
	row, err := q.GetRoleByID(ctx, roleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.NewRoleNotFoundException(roleID)
		}
		return nil, err
	}
	codes, _ := q.ListRolePermissionCodes(ctx, roleID)
	hasAll := false
	for _, c := range codes {
		if c == "ALL_FUNCTIONS" {
			hasAll = true
		}
	}
	if hasAll && !s.hasAllFunctions(auth) {
		return nil, &core.NoAuthorizationException{Message: "You are not allowed to manage this role."}
	}
	count, err := q.CountRoleAssociatedWithUsers(ctx, roleID)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.NewRoleAssociatedException("error.msg.role.associated.with.users.disabled",
			"Role is associated with users. It cannot be disabled.")
	}
	if err := q.SetRoleDisabled(ctx, postgres.SetRoleDisabledParams{ID: roleID, IsDisabled: true}); err != nil {
		return nil, err
	}
	_ = row
	return &core.CommandProcessingResult{ResourceID: &roleID, Changes: map[string]any{"disabled": true}}, nil
}
