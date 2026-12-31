package service

import (
	"context"
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	sec "github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/identity-access/internal/store/postgres"
	userdata "github.com/jbkolaka/fineract-go/identity-access/internal/useradministration/data"
	"github.com/jbkolaka/fineract-go/identity-access/internal/useradministration/exception"
)

type PermissionService struct {
	store *postgres.Store
}

func NewPermissionService(store *postgres.Store) *PermissionService {
	return &PermissionService{store: store}
}

func (s *PermissionService) q() *postgres.Queries {
	return s.store.Query
}

func (s *PermissionService) RetrieveAllPermissions(ctx context.Context, makerCheckerable bool) ([]userdata.PermissionData, error) {
	q := s.q()
	rows, err := q.ListPermissions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]userdata.PermissionData, 0, len(rows))
	for _, p := range rows {
		data := userdata.PermissionData{
			ID:              core.Int64Ptr(p.ID),
			Code:            p.Code,
			Grouping:        textValue(p.Grouping),
			EntityName:      textValue(p.EntityName),
			ActionName:      textValue(p.ActionName),
			CanMakerChecker: p.CanMakerChecker,
		}
		if makerCheckerable {
			data.MakerCheckerEnabled = &p.CanMakerChecker
		}
		out = append(out, data)
	}
	return out, nil
}

func (s *PermissionService) UpdateMakerCheckerPermissions(ctx context.Context, auth *sec.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := cmd.CheckForUnsupportedParameters(map[string]bool{"permissions": true}); err != nil {
		return nil, err
	}
	raw, _ := cmd.Value["permissions"].(map[string]any)
	if raw == nil {
		return nil, &core.InvalidJsonException{}
	}
	q := s.q()
	allPerms, err := q.ListPermissions(ctx)
	if err != nil {
		return nil, err
	}
	byCode := map[string]postgres.ListPermissionsRow{}
	for _, p := range allPerms {
		byCode[p.Code] = p
	}
	changes := map[string]any{}
	for code, val := range raw {
		bv, ok := val.(bool)
		if !ok {
			continue
		}
		if strings.HasSuffix(code, "_CHECKER") || strings.HasPrefix(code, "READ_") {
			return nil, exception.NewPermissionNotFoundException(code)
		}
		p, ok := byCode[code]
		if !ok {
			// case-insensitive fallback
			for _, pp := range allPerms {
				if strings.EqualFold(pp.Code, code) {
					p = pp
					ok = true
					break
				}
			}
		}
		if !ok {
			return nil, exception.NewPermissionNotFoundException(code)
		}
		// grouping special rejected
		if strings.EqualFold(textValue(p.Grouping), "special") {
			return nil, exception.NewPermissionNotFoundException(code)
		}
		if p.CanMakerChecker != bv {
			if err := q.UpdatePermissionMakerChecker(ctx, postgres.UpdatePermissionMakerCheckerParams{ID: p.ID, CanMakerChecker: bv}); err != nil {
				return nil, err
			}
			changes[code] = bv
		}
	}
	return &core.CommandProcessingResult{Changes: changes}, nil
}
