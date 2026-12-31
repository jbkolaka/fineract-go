package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jbkolaka/fineract-go/client-organisation/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	GroupStatusPending int32 = 100
	GroupStatusActive  int32 = 300
	GroupStatusClosed  int32 = 600
)

// GroupData mirrors org.apache.fineract.portfolio.group.data.GroupGeneralData.
type GroupData struct {
	ID             int64   `json:"id"`
	AccountNo      string  `json:"accountNo,omitempty"`
	ExternalID     string  `json:"externalId,omitempty"`
	Name           string  `json:"name"`
	OfficeID       int64   `json:"officeId"`
	OfficeName     string  `json:"officeName"`
	StaffID        *int64  `json:"staffId,omitempty"`
	ParentID       *int64  `json:"parentId,omitempty"`
	LevelID        int32   `json:"groupLevel"`
	Hierarchy      string  `json:"hierarchy,omitempty"`
	Status         int32   `json:"status"`
	Active         bool    `json:"active"`
	ActivationDate string  `json:"activationDate,omitempty"`
	ClosedDate     string  `json:"closedDate,omitempty"`
	ClientIDs      []int64 `json:"clientIds,omitempty"`
}

// GroupService translates GroupRead/WritePlatformService (groups & centers).
type GroupService struct {
	store *postgres.Store
}

func NewGroupService(store *postgres.Store) *GroupService {
	return &GroupService{store: store}
}

func (s *GroupService) ListGroups(ctx context.Context, user *security.AuthenticatedUser, officeID *int64, name string, limit, offset int32) ([]GroupData, error) {
	if err := user.ValidateHasReadPermission("GROUP"); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}
	params := postgres.ListGroupsByHierarchyParams{
		Hierarchy: pgtype.Text{String: user.Data.OfficeHierarchy + "%", Valid: true},
		Limit:     limit,
		Offset:    offset,
	}
	if officeID != nil {
		params.OfficeID = pgtype.Int8{Int64: *officeID, Valid: true}
	}
	if name != "" {
		params.Name = pgtype.Text{String: name, Valid: true}
	}
	rows, err := s.store.Query.ListGroupsByHierarchy(ctx, params)
	if err != nil {
		return nil, err
	}
	out := make([]GroupData, 0, len(rows))
	for _, r := range rows {
		out = append(out, groupFromRow(r.ID, r.AccountNo, r.ExternalID, r.DisplayName, r.OfficeID, r.OfficeName, r.StaffID, r.ParentID, r.LevelID, r.Hierarchy, r.StatusEnum, r.ActivationDate, r.ClosedonDate))
	}
	return out, nil
}

func (s *GroupService) GetGroup(ctx context.Context, user *security.AuthenticatedUser, id int64) (*GroupData, error) {
	if err := user.ValidateHasReadPermission("GROUP"); err != nil {
		return nil, err
	}
	r, err := s.store.Query.GetGroupByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.group.id.invalid",
				DefaultUserMessage:       fmt.Sprintf("Group with identifier %d does not exist.", id),
			}
		}
		return nil, err
	}
	if err := user.ValidateAccessRights(r.OfficeHierarchy.String); err != nil {
		return nil, err
	}
	g := groupFromRow(r.ID, r.AccountNo, r.ExternalID, r.DisplayName, r.OfficeID, r.OfficeName, r.StaffID, r.ParentID, r.LevelID, r.Hierarchy, r.StatusEnum, r.ActivationDate, r.ClosedonDate)
	if cids, err := s.store.Query.ListGroupClientIDs(ctx, id); err == nil {
		g.ClientIDs = cids
	}
	return &g, nil
}

func (s *GroupService) CreateGroup(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("GROUP"); err != nil {
		return nil, err
	}
	officeID := cmd.ExtractLong("officeId")
	name := cmd.ExtractString("name")
	if officeID == nil || *officeID <= 0 || name == "" {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.group.required", "officeId and name are required.", "name"),
		}}
	}
	status := GroupStatusPending
	var actDate pgtype.Date
	if cmd.BooleanPrimitiveValueOfParameterNamed("active") {
		status = GroupStatusActive
		if ad, err := cmd.LocalDate("activationDate"); err != nil {
			return nil, err
		} else if ad != nil {
			actDate = postgres.Date(*ad)
		} else {
			actDate = postgres.Date(time.Now().UTC())
		}
	}
	var staffID pgtype.Int8
	if v := cmd.ExtractLong("staffId"); v != nil && *v > 0 {
		staffID = pgtype.Int8{Int64: *v, Valid: true}
	}
	var parentID pgtype.Int8
	parentHierarchy := "."
	if v := cmd.ExtractLong("centerId"); v != nil && *v > 0 {
		parentID = pgtype.Int8{Int64: *v, Valid: true}
		if p, err := s.store.Query.GetGroupByID(ctx, *v); err == nil && p.Hierarchy.Valid {
			parentHierarchy = p.Hierarchy.String
		}
	}
	var subDate pgtype.Date
	if sd, err := cmd.LocalDate("submittedOnDate"); err != nil {
		return nil, err
	} else if sd != nil {
		subDate = postgres.Date(*sd)
	} else {
		subDate = postgres.Date(time.Now().UTC())
	}
	var id int64
	err := s.store.WithTx(ctx, func(q *postgres.Queries) error {
		gid, err := q.CreateGroup(ctx, postgres.CreateGroupParams{
			ExternalID:      postgres.Text(cmd.ExtractString("externalId")),
			StatusEnum:      status,
			ActivationDate:  actDate,
			OfficeID:        *officeID,
			StaffID:         staffID,
			ParentID:        parentID,
			LevelID:         2,
			DisplayName:     name,
			SubmittedonDate: subDate,
		})
		if err != nil {
			return err
		}
		id = gid
		hierarchy := fmt.Sprintf("%s%d.", parentHierarchy, gid)
		accNo := core.FormatAccountNumber(gid, "")
		return q.UpdateGroupHierarchyAndAccountNo(ctx, postgres.UpdateGroupHierarchyAndAccountNoParams{
			ID:        gid,
			Hierarchy: postgres.Text(hierarchy),
			AccountNo: postgres.Text(accNo),
		})
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.group.duplicate",
				DefaultUserMessage:       "Group with this name or externalId already exists in the office.",
			}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id, GroupID: &id, OfficeID: officeID}, nil
}

func (s *GroupService) ActivateGroup(ctx context.Context, user *security.AuthenticatedUser, id int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("ACTIVATE_GROUP"); err != nil {
		return nil, err
	}
	g, err := s.store.Query.GetGroupByID(ctx, id)
	if err != nil {
		return nil, &core.ResourceNotFoundException{GlobalisationMessageCode: "error.msg.group.id.invalid", DefaultUserMessage: "Group not found."}
	}
	if err := user.ValidateAccessRights(g.OfficeHierarchy.String); err != nil {
		return nil, err
	}
	if g.StatusEnum == GroupStatusActive {
		return nil, &core.PlatformDomainRuleException{
			GlobalisationMessageCode: "error.msg.group.already.active",
			DefaultUserMessage:       "Group is already active.",
		}
	}
	ad := time.Now().UTC()
	if parsed, err := cmd.LocalDate("activationDate"); err != nil {
		return nil, err
	} else if parsed != nil {
		ad = *parsed
	}
	if err := s.store.Query.ActivateGroup(ctx, postgres.ActivateGroupParams{ID: id, ActivationDate: postgres.Date(ad)}); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id, GroupID: &id, OfficeID: &g.OfficeID}, nil
}

func (s *GroupService) CloseGroup(ctx context.Context, user *security.AuthenticatedUser, id int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("CLOSE_GROUP"); err != nil {
		return nil, err
	}
	g, err := s.store.Query.GetGroupByID(ctx, id)
	if err != nil {
		return nil, &core.ResourceNotFoundException{GlobalisationMessageCode: "error.msg.group.id.invalid", DefaultUserMessage: "Group not found."}
	}
	cd := time.Now().UTC()
	if parsed, err := cmd.LocalDate("closureDate"); err != nil {
		return nil, err
	} else if parsed != nil {
		cd = *parsed
	}
	var reason pgtype.Int4
	if r := cmd.ExtractIntegerSansLocale("closureReasonId"); r != nil {
		reason = pgtype.Int4{Int32: int32(*r), Valid: true}
	}
	if err := s.store.Query.CloseGroup(ctx, postgres.CloseGroupParams{ID: id, ClosedonDate: postgres.Date(cd), ClosureReasonCvID: reason}); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id, GroupID: &id, OfficeID: &g.OfficeID}, nil
}

func (s *GroupService) UpdateMembership(ctx context.Context, user *security.AuthenticatedUser, id int64, cmd *core.JsonCommand, associate bool) (*core.CommandProcessingResult, error) {
	perm := "ASSOCIATECLIENTS_GROUP"
	if !associate {
		perm = "DISASSOCIATECLIENTS_GROUP"
	}
	if err := user.ValidateHasPermissionTo(perm); err != nil {
		return nil, err
	}
	raw, ok := cmd.Value["clientMembers"].([]any)
	if !ok || len(raw) == 0 {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.group.clientMembers.empty", "clientMembers must be a non-empty array.", "clientMembers"),
		}}
	}
	err := s.store.WithTx(ctx, func(q *postgres.Queries) error {
		for _, item := range raw {
			var cid int64
			switch v := item.(type) {
			case float64:
				cid = int64(v)
			default:
				continue
			}
			if cid <= 0 {
				continue
			}
			if associate {
				if err := q.AddGroupClient(ctx, postgres.AddGroupClientParams{GroupID: id, ClientID: cid}); err != nil {
					return err
				}
			} else {
				if err := q.RemoveGroupClient(ctx, postgres.RemoveGroupClientParams{GroupID: id, ClientID: cid}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id, GroupID: &id}, nil
}

func groupFromRow(id int64, accNo, ext pgtype.Text, name string, officeID int64, officeName string, staffID, parentID pgtype.Int8, levelID int32, hierarchy pgtype.Text, status int32, actDate, closeDate pgtype.Date) GroupData {
	g := GroupData{
		ID:         id,
		AccountNo:  accNo.String,
		ExternalID: ext.String,
		Name:       name,
		OfficeID:   officeID,
		OfficeName: officeName,
		LevelID:    levelID,
		Hierarchy:  hierarchy.String,
		Status:     status,
		Active:     status == GroupStatusActive,
	}
	if staffID.Valid {
		v := staffID.Int64
		g.StaffID = &v
	}
	if parentID.Valid {
		v := parentID.Int64
		g.ParentID = &v
	}
	if actDate.Valid {
		g.ActivationDate = actDate.Time.Format("2006-01-02")
	}
	if closeDate.Valid {
		g.ClosedDate = closeDate.Time.Format("2006-01-02")
	}
	return g
}
