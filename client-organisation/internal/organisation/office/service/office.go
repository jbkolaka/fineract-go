package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/jbkolaka/fineract-go/client-organisation/internal/organisation/office/data"
	"github.com/jbkolaka/fineract-go/client-organisation/pkg/organisation/office/domain"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

// OfficeService mirrors OfficeWriteServiceImpl and OfficeReadPlatformServiceImpl.
type OfficeService struct {
	store *postgres.Store
}

func NewOfficeService(store *postgres.Store) *OfficeService {
	return &OfficeService{store: store}
}

func toDate(t time.Time) pgtype.Date {
	return pgtype.Date{Time: t, Valid: true}
}

func fromDate(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := d.Time.UTC()
	return &t
}

func nullableText(s string) pgtype.Text {
	if strings.TrimSpace(s) == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: strings.TrimSpace(s), Valid: true}
}

func textValue(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	v := t.String
	return &v
}

func nullableInt8(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func int8Value(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	n := v.Int64
	return &n
}

func (s *OfficeService) parseOpeningDate(openingDateStr, dateFormat, localeStr string) (*time.Time, error) {
	if strings.TrimSpace(openingDateStr) == "" {
		return nil, nil
	}
	if strings.TrimSpace(dateFormat) != "" {
		return core.ParseFineractDate(openingDateStr, "openingDate", dateFormat, localeStr)
	}
	if t, err := time.Parse("2006-01-02", openingDateStr); err == nil {
		utc := t.UTC()
		return &utc, nil
	}
	return core.ParseFineractDate(openingDateStr, "openingDate", dateFormat, localeStr)
}

// findOfficeHierarchy mirrors OfficeRepositoryWrapper.findOfficeHierarchy: loads the
// office and all its descendants so hierarchy generation can run on the in-memory tree.
func (s *OfficeService) findOfficeHierarchy(ctx context.Context, q *postgres.Queries, id int64) (*domain.Office, error) {
	rows, err := q.ListOfficeHierarchy(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]*domain.Office, len(rows))
	var root *domain.Office
	for _, r := range rows {
		o := &domain.Office{
			ID:         r.ID,
			Name:       r.Name,
			Hierarchy:  textOrEmpty(r.Hierarchy),
			ExternalID: core.ProduceExternalID(textOrEmpty(r.ExternalID)),
			Children:   []*domain.Office{},
		}
		if r.OpeningDate.Valid {
			o.OpeningDate = r.OpeningDate.Time.UTC()
		}
		byID[r.ID] = o
		if r.ParentID.Valid {
			v := r.ParentID.Int64
			o.ParentID = &v
		}
		if r.ID == id {
			root = o
		}
	}
	if root == nil {
		return nil, &domain.OfficeNotFoundException{ID: &id}
	}
	for _, o := range byID {
		if o.ParentID != nil {
			if p, ok := byID[*o.ParentID]; ok {
				p.AddChild(o)
				o.Parent = p
			}
		}
	}
	return root, nil
}

// validateUserPriviledgeOnOfficeAndRetrieve mirrors OfficeWriteServiceImpl's method of the same name.
func (s *OfficeService) validateUserPriviledgeOnOfficeAndRetrieve(ctx context.Context, q *postgres.Queries,
	user *security.AuthenticatedUser, officeID *int64) (*domain.Office, error) {
	userOffice, err := s.findOfficeHierarchy(ctx, q, user.Data.OfficeID)
	if err != nil {
		return nil, err
	}
	if officeID == nil || userOffice.DoesNotHaveAnOfficeInHierarchyWithID(*officeID) {
		if officeID != nil {
			if _, err := s.findOfficeHierarchy(ctx, q, *officeID); err != nil {
				return nil, err
			}
		}
		return nil, &core.NoAuthorizationException{Message: "User does not have sufficient privileges to act on the provided office."}
	}
	if userOffice.IdentifiedBy(*officeID) {
		return userOffice, nil
	}
	return s.findOfficeHierarchy(ctx, q, *officeID)
}

func (s *OfficeService) handleOfficeDataIntegrityIssues(name, externalID string, err error) error {
	if err != nil && err.Error() != "" {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "m_office_external_id_key"):
			return &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.office.duplicate.externalId",
				DefaultUserMessage:       "Office with externalId `" + externalID + "` already exists",
				ParameterName:            "externalId", Args: []any{externalID},
			}
		case strings.Contains(msg, "m_office_name_key"):
			return &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.office.duplicate.name",
				DefaultUserMessage:       "Office with name `" + name + "` already exists",
				ParameterName:            "name", Args: []any{name},
			}
		}
	}
	return &core.PlatformDataIntegrityException{
		GlobalisationMessageCode: "error.msg.office.unknown.data.integrity.issue",
		DefaultUserMessage:       "Unknown data integrity issue with resource.",
	}
}

// CreateOffice mirrors OfficeWriteServiceImpl.createOffice.
func (s *OfficeService) CreateOffice(ctx context.Context, user *security.AuthenticatedUser,
	req data.OfficeCreateRequest) (*data.OfficeCreateResponse, error) {
	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.store.Query.WithTx(tx)

	parent, err := s.validateUserPriviledgeOnOfficeAndRetrieve(ctx, q, user, req.ParentID)
	if err != nil {
		return nil, err
	}
	openingDate, err := s.parseOpeningDate(req.OpeningDate, req.DateFormat, req.Locale)
	if err != nil {
		return nil, err
	}
	if openingDate == nil {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.office.openingDate.cannot.be.blank", "The parameter `openingDate` is mandatory.", "openingDate"),
		}}
	}
	office := domain.Create(parent, req.Name, *openingDate, core.ProduceExternalID(req.ExternalID))
	id, err := q.CreateOffice(ctx, postgres.CreateOfficeParams{
		ParentID:    nullableInt8(office.ParentID),
		Name:        office.Name,
		OpeningDate: toDate(office.OpeningDate),
		ExternalID:  nullableText(office.ExternalID.GetValue()),
	})
	if err != nil {
		return nil, s.handleOfficeDataIntegrityIssues(req.Name, req.ExternalID, err)
	}
	office.ID = id
	office.GenerateHierarchy()
	if err := q.UpdateOfficeHierarchy(ctx, postgres.UpdateOfficeHierarchyParams{
		ID:        id,
		Hierarchy: nullableText(office.Hierarchy),
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &data.OfficeCreateResponse{OfficeID: id, ResourceID: id}, nil
}

// UpdateOffice mirrors OfficeWriteServiceImpl.updateOffice.
func (s *OfficeService) UpdateOffice(ctx context.Context, user *security.AuthenticatedUser,
	req data.OfficeUpdateRequest) (*data.OfficeUpdateResponse, error) {
	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.store.Query.WithTx(tx)

	office, err := s.validateUserPriviledgeOnOfficeAndRetrieve(ctx, q, user, &req.ID)
	if err != nil {
		return nil, err
	}
	newOpeningDate, err := s.parseOpeningDate(req.OpeningDate, req.DateFormat, req.Locale)
	if err != nil {
		return nil, err
	}
	var newExternalID core.ExternalId
	if strings.TrimSpace(req.ExternalID) != "" {
		newExternalID = core.ProduceExternalID(req.ExternalID)
	}
	changes := office.Update(req.Name, newOpeningDate, newExternalID)

	if req.ParentID != nil {
		if office.Parent == nil {
			return nil, &domain.RootOfficeParentCannotBeUpdated{}
		}
		if *req.ParentID != office.Parent.ID {
			parent, err := s.validateUserPriviledgeOnOfficeAndRetrieve(ctx, q, user, req.ParentID)
			if err != nil {
				return nil, err
			}
			if err := office.UpdateParent(parent); err != nil {
				return nil, err
			}
			changes["parentId"] = *req.ParentID
		}
	}

	if newOpeningDate != nil {
		if _, ok := changes["openingDate"]; ok {
			changes["openingDate"] = req.OpeningDate
			if strings.TrimSpace(req.DateFormat) != "" {
				changes["dateFormat"] = req.DateFormat
			}
			if strings.TrimSpace(req.Locale) != "" {
				changes["locale"] = req.Locale
			}
		}
	}

	if len(changes) > 0 {
		err = q.UpdateOffice(ctx, postgres.UpdateOfficeParams{
			ID:          office.ID,
			Name:        office.Name,
			OpeningDate: toDate(office.OpeningDate),
			ExternalID:  nullableText(office.ExternalID.GetValue()),
			ParentID:    nullableInt8(office.ParentID),
			Hierarchy:   nullableText(office.Hierarchy),
		})
		if err != nil {
			return nil, s.handleOfficeDataIntegrityIssues(req.Name, req.ExternalID, err)
		}
		if _, ok := changes["parentId"]; ok {
			if err := s.updateSubtreeHierarchy(ctx, q, office); err != nil {
				return nil, err
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &data.OfficeUpdateResponse{OfficeID: office.ID, ResourceID: office.ID, Changes: changes}, nil
}

func (s *OfficeService) updateSubtreeHierarchy(ctx context.Context, q *postgres.Queries, office *domain.Office) error {
	for _, child := range office.Children {
		child.GenerateHierarchy()
		if err := q.UpdateOfficeHierarchy(ctx, postgres.UpdateOfficeHierarchyParams{
			ID:        child.ID,
			Hierarchy: nullableText(child.Hierarchy),
		}); err != nil {
			return err
		}
		if err := s.updateSubtreeHierarchy(ctx, q, child); err != nil {
			return err
		}
	}
	return nil
}

func textOrEmpty(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

func toOfficeData(id int64, name string, openingDate pgtype.Date, hierarchy, externalID pgtype.Text, parentID pgtype.Int8, parentName pgtype.Text) data.OfficeData {
	hierarchyValue := textOrEmpty(hierarchy)
	return data.OfficeData{
		ID:            &id,
		Name:          name,
		NameDecorated: data.NameDecoratedFromHierarchy(hierarchyValue, name),
		ExternalID:    textValue(externalID),
		OpeningDate:   fromDate(openingDate),
		Hierarchy:     hierarchyValue,
		ParentID:      int8Value(parentID),
		ParentName:    textOrEmpty(parentName),
	}
}

// RetrieveOffices mirrors OfficeReadPlatformServiceImpl.retrieveAllOffices.
func (s *OfficeService) RetrieveOffices(ctx context.Context, user *security.AuthenticatedUser,
	includeAllOffices bool, orderBy, sortOrder string) ([]data.OfficeData, error) {
	if err := validateOrderBy(orderBy); err != nil {
		return nil, err
	}
	if err := validateSortOrder(sortOrder); err != nil {
		return nil, err
	}
	pattern := user.Data.OfficeHierarchy + "%"
	if includeAllOffices {
		pattern = ".%"
	}
	rows, err := s.store.Query.ListOfficesByHierarchy(ctx, nullableText(pattern))
	if err != nil {
		return nil, err
	}
	result := make([]data.OfficeData, 0, len(rows))
	for _, r := range rows {
		result = append(result, data.OfficeData{
			ID:            &r.ID,
			Name:          r.Name,
			NameDecorated: data.NameDecoratedFromHierarchy(r.Hierarchy.String, r.Name),
			ExternalID:    textValue(r.ExternalID),
			OpeningDate:   fromDate(r.OpeningDate),
			Hierarchy:     r.Hierarchy.String,
			ParentID:      int8Value(r.ParentID),
			ParentName:    textOrEmpty(r.ParentName),
		})
	}
	if orderBy != "" {
		sortOffices(result, orderBy, !strings.EqualFold(sortOrder, "DESC"))
	}
	return result, nil
}

func validateOrderBy(v string) error {
	switch v {
	case "", "id", "name", "nameDecorated", "externalId", "hierarchy", "openingDate":
		return nil
	default:
		return &core.InputValidationException{Message: "invalid orderBy value '" + v + "'"}
	}
}

func validateSortOrder(v string) error {
	switch strings.ToUpper(v) {
	case "", "ASC", "DESC":
		return nil
	default:
		return &core.InputValidationException{Message: "invalid sortOrder value '" + v + "'"}
	}
}

func sortOffices(items []data.OfficeData, orderBy string, ascending bool) {
	less := func(i, j int) bool {
		a, b := items[i], items[j]
		switch orderBy {
		case "name", "nameDecorated":
			return a.Name < b.Name
		case "externalId":
			return textOrEmptyPtr(a.ExternalID) < textOrEmptyPtr(b.ExternalID)
		case "hierarchy":
			return a.Hierarchy < b.Hierarchy
		case "openingDate":
			if a.OpeningDate == nil || b.OpeningDate == nil {
				return a.OpeningDate != nil
			}
			return a.OpeningDate.Before(*b.OpeningDate)
		default:
			return *a.ID < *b.ID
		}
	}
	for i := 1; i < len(items); i++ {
		for j := i; j > 0; j-- {
			cmp := less(j, j-1)
			if !ascending {
				cmp = !cmp
			}
			if cmp {
				items[j], items[j-1] = items[j-1], items[j]
			} else {
				break
			}
		}
	}
}

func textOrEmptyPtr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// RetrieveOffice mirrors OfficeReadPlatformServiceImpl.retrieveOffice.
func (s *OfficeService) RetrieveOffice(ctx context.Context, id int64, template bool) (data.OfficeData, error) {
	row, err := s.store.Query.GetOfficeByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return data.OfficeData{}, &domain.OfficeNotFoundException{ID: &id}
		}
		return data.OfficeData{}, err
	}
	office := toOfficeData(row.ID, row.Name, row.OpeningDate, row.Hierarchy, row.ExternalID, row.ParentID, row.ParentName)
	if template {
		parents, err := s.RetrieveAllowedParents(ctx, id)
		if err != nil {
			return data.OfficeData{}, err
		}
		office.AllowedParents = parents
	}
	return office, nil
}

// RetrieveOfficeByExternalID mirrors retrieveOfficeWithExternalId.
func (s *OfficeService) RetrieveOfficeByExternalID(ctx context.Context, externalID string, template bool) (data.OfficeData, error) {
	ext := core.ProduceExternalID(externalID)
	if err := ext.ThrowExceptionIfEmpty(); err != nil {
		return data.OfficeData{}, err
	}
	row, err := s.store.Query.GetOfficeByExternalID(ctx, nullableText(ext.GetValue()))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return data.OfficeData{}, &domain.OfficeNotFoundException{ExternalID: &ext}
		}
		return data.OfficeData{}, err
	}
	office := toOfficeData(row.ID, row.Name, row.OpeningDate, row.Hierarchy, row.ExternalID, row.ParentID, row.ParentName)
	if template {
		parents, err := s.RetrieveAllowedParents(ctx, row.ID)
		if err != nil {
			return data.OfficeData{}, err
		}
		office.AllowedParents = parents
	}
	return office, nil
}

// RetrieveAllowedParents mirrors OfficeReadPlatformServiceImpl.retrieveAllowedParents:
// all offices that are not the office itself or a descendant of it.
func (s *OfficeService) RetrieveAllowedParents(ctx context.Context, officeID int64) ([]data.OfficeData, error) {
	rows, err := s.store.Query.ListOfficesByHierarchy(ctx, nullableText(".%"))
	if err != nil {
		return nil, err
	}
	target, err := s.RetrieveOffice(ctx, officeID, false)
	if err != nil {
		return nil, err
	}
	parents := []data.OfficeData{}
	for _, r := range rows {
		if r.ID == officeID || strings.HasPrefix(r.Hierarchy.String, target.Hierarchy) {
			continue
		}
		parents = append(parents, data.Dropdown(r.ID, r.Name, data.NameDecoratedFromHierarchy(r.Hierarchy.String, r.Name)))
	}
	return parents, nil
}

func (s *OfficeService) RetrieveAllOfficesForDropdown(ctx context.Context) ([]data.OfficeData, error) {
	rows, err := s.store.Query.ListOfficesByHierarchy(ctx, nullableText(".%"))
	if err != nil {
		return nil, err
	}
	items := make([]data.OfficeData, 0, len(rows))
	for _, r := range rows {
		items = append(items, data.Dropdown(r.ID, r.Name, data.NameDecoratedFromHierarchy(r.Hierarchy.String, r.Name)))
	}
	return items, nil
}

func (s *OfficeService) RetrieveNewOfficeTemplate(ctx context.Context) (data.OfficeData, error) {
	parents, err := s.RetrieveAllOfficesForDropdown(ctx)
	if err != nil {
		return data.OfficeData{}, err
	}
	today := core.Date(time.Now().Year(), time.Now().Month(), time.Now().Day())
	return data.Template(parents, today), nil
}

// FetchOfficeHierarchy mirrors findOfficeHierarchy and is used by client creation/validation.
func (s *OfficeService) FetchOfficeHierarchy(ctx context.Context, id int64) (*domain.Office, error) {
	return s.findOfficeHierarchy(ctx, s.store.Query, id)
}
