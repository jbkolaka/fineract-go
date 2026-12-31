package service

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/jbkolaka/fineract-go/accounting/pkg/accounting/common"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/glaccount/command"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/glaccount/data"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/glaccount/exception"
	"github.com/jbkolaka/fineract-go/accounting/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type GLAccountService struct {
	store *postgres.Store
}

func NewGLAccountService(store *postgres.Store) *GLAccountService {
	return &GLAccountService{store: store}
}

func (s *GLAccountService) RetrieveAllGLAccounts(ctx context.Context, accountClassification *int, searchParam string,
	usage *int, manualTransactionsAllowed *bool, disabled *bool, runningBalanceRequired bool) ([]data.GLAccountData, error) {
	if accountClassification != nil {
		if _, ok := common.GLAccountTypeFromInt(*accountClassification); !ok {
			return nil, exception.InvalidClassification(*accountClassification)
		}
	}
	if usage != nil {
		if _, ok := common.GLAccountUsageFromInt(*usage); !ok {
			return nil, exception.InvalidClassification(*accountClassification)
		}
	}
	params := postgres.ListGLAccountsParams{
		FetchRunningBalance:  postgres.BoolPtr(&runningBalanceRequired),
		Classification:       postgres.Int4Ptr(accountClassification),
		Usage:                postgres.Int4Ptr(usage),
		ManualEntriesAllowed: postgres.BoolPtr(manualTransactionsAllowed),
		Disabled:             postgres.BoolPtr(disabled),
		SearchParam:          postgres.TextPtr(nil),
	}
	if strings.TrimSpace(searchParam) != "" {
		sp := strings.TrimSpace(searchParam)
		params.SearchParam = postgres.TextPtr(&sp)
	}
	rows, err := s.store.Query.ListGLAccounts(ctx, params)
	if err != nil {
		return nil, err
	}
	out := make([]data.GLAccountData, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapGLAccountRow(row))
	}
	return out, nil
}

func (s *GLAccountService) RetrieveGLAccountById(ctx context.Context, glAccountID int64, runningBalanceRequired bool) (*data.GLAccountData, error) {
	row, err := s.store.Query.GetGLAccountByID(ctx, postgres.GetGLAccountByIDParams{
		ID:                  glAccountID,
		FetchRunningBalance: postgres.BoolPtr(&runningBalanceRequired),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.NotFound(glAccountID)
		}
		return nil, err
	}
	d := mapGLAccountRow(row)
	return &d, nil
}

func (s *GLAccountService) RetrieveNewGLAccountDetails(ctx context.Context, accountType *int) (*data.GLAccountData, error) {
	defaults := data.SensibleDefaultsForNewGLAccountCreation(accountType)
	return s.AddTemplateDetails(ctx, &defaults)
}

func (s *GLAccountService) AddTemplateDetails(ctx context.Context, account *data.GLAccountData) (*data.GLAccountData, error) {
	out := *account
	out.AccountTypeOptions = common.GLAccountTypeOptions()
	out.UsageOptions = common.GLAccountUsageOptions()
	headerOptions := func(t common.GLAccountType) ([]data.GLAccountData, error) {
		classification := int(t)
		usage := int(common.GLAccountUsageHeader)
		disabled := false
		list, err := s.RetrieveAllGLAccounts(ctx, &classification, "", &usage, nil, &disabled, false)
		if err != nil {
			return nil, err
		}
		if len(list) == 0 {
			return nil, nil
		}
		return list, nil
	}
	var err error
	if out.AssetHeaderAccountOptions, err = headerOptions(common.GLAccountTypeAsset); err != nil {
		return nil, err
	}
	if out.LiabilityHeaderAccountOptions, err = headerOptions(common.GLAccountTypeLiability); err != nil {
		return nil, err
	}
	if out.EquityHeaderAccountOptions, err = headerOptions(common.GLAccountTypeEquity); err != nil {
		return nil, err
	}
	if out.IncomeHeaderAccountOptions, err = headerOptions(common.GLAccountTypeIncome); err != nil {
		return nil, err
	}
	if out.ExpenseHeaderAccountOptions, err = headerOptions(common.GLAccountTypeExpense); err != nil {
		return nil, err
	}
	var optErr error
	out.AllowedAssetsTagOptions, optErr = s.listCodeValues(ctx, common.AssetAccountTagsCodeName)
	if optErr != nil {
		return nil, optErr
	}
	out.AllowedLiabilitiesTagOptions, optErr = s.listCodeValues(ctx, common.LiabilityAccountTagsCodeName)
	if optErr != nil {
		return nil, optErr
	}
	out.AllowedEquityTagOptions, optErr = s.listCodeValues(ctx, common.EquityAccountTagsCodeName)
	if optErr != nil {
		return nil, optErr
	}
	out.AllowedIncomeTagOptions, optErr = s.listCodeValues(ctx, common.IncomeAccountTagsCodeName)
	if optErr != nil {
		return nil, optErr
	}
	out.AllowedExpensesTagOptions, optErr = s.listCodeValues(ctx, common.ExpenseAccountTagsCodeName)
	if optErr != nil {
		return nil, optErr
	}
	return &out, nil
}

func (s *GLAccountService) listCodeValues(ctx context.Context, codeName string) ([]common.CodeValueData, error) {
	rows, err := s.store.Query.ListCodeValuesByCodeName(ctx, postgres.TextPtr(&codeName))
	if err != nil {
		return nil, err
	}
	out := make([]common.CodeValueData, 0, len(rows))
	for _, row := range rows {
		id := int64(row.ID)
		position := int(row.OrderPosition)
		active := row.IsActive
		mandatory := row.IsMandatory
		item := common.CodeValueData{ID: &id, Name: postgres.StringValue(row.CodeValue), Position: &position, Active: &active, Mandatory: &mandatory}
		if row.CodeDescription.Valid {
			d := row.CodeDescription.String
			item.Description = &d
		}
		out = append(out, item)
	}
	return out, nil
}

func (s *GLAccountService) CreateGLAccount(ctx context.Context, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	c, err := command.FromJson(cmd)
	if err != nil {
		return nil, err
	}
	if err := c.ValidateForCreate(); err != nil {
		return nil, err
	}
	var parent *data.GLAccountData
	if c.ParentID != nil {
		parent, err = s.RetrieveGLAccountById(ctx, *c.ParentID, false)
		if err != nil {
			return nil, err
		}
		if parent.Usage != nil && parent.Usage.ID == int64(common.GLAccountUsageDetail) {
			return nil, exception.InvalidParent(*c.ParentID)
		}
	}
	accountType, _ := common.GLAccountTypeFromInt(*c.Type)
	var tagID pgtype.Int4
	if c.TagID != nil {
		if err := s.validateTag(ctx, s.store.Query, *c.TagID, accountType); err != nil {
			return nil, err
		}
		tagID = postgres.Int4Ptr(intPtr(int(*c.TagID)))
	}
	disabled := false
	if c.Disabled != nil {
		disabled = *c.Disabled
	}
	manual := false
	if c.ManualEntriesAllowed != nil {
		manual = *c.ManualEntriesAllowed
	}
	usage := int(common.GLAccountUsageHeader)
	if c.Usage != nil {
		usage = *c.Usage
	}
	var desc pgtype.Text
	if c.Description != nil {
		desc = postgres.TextPtr(c.Description)
	}
	var id int64
	err = s.store.WithTx(ctx, func(q *postgres.Queries) error {
		id, err = q.CreateGLAccount(ctx, postgres.CreateGLAccountParams{
			Name:                        c.Name,
			ParentID:                    postgres.Int8Ptr(c.ParentID),
			Hierarchy:                   postgres.TextPtr(strPtr(".")),
			GlCode:                      c.GlCode,
			Disabled:                    disabled,
			ManualJournalEntriesAllowed: manual,
			AccountUsage:                int16(usage),
			ClassificationEnum:          int16(*c.Type),
			TagID:                       tagID,
			Description:                 desc,
		})
		if err != nil {
			return err
		}
		hierarchy := "."
		if parent != nil {
			hierarchy = parentHierarchy(parent) + formatInt(id) + "."
		}
		return q.UpdateGLAccountHierarchy(ctx, postgres.UpdateGLAccountHierarchyParams{
			ID:        id,
			Hierarchy: postgres.TextPtr(&hierarchy),
		})
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) || strings.Contains(err.Error(), "acc_gl_code") {
			return nil, exception.Duplicate(c.GlCode)
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *GLAccountService) UpdateGLAccount(ctx context.Context, glAccountID int64, cmd *core.JsonCommand, userID int64) (*core.CommandProcessingResult, error) {
	c, err := command.FromJson(cmd)
	if err != nil {
		return nil, err
	}
	if err := c.ValidateForUpdate(); err != nil {
		return nil, err
	}
	existing, err := s.RetrieveGLAccountById(ctx, glAccountID, false)
	if err != nil {
		return nil, err
	}
	if c.Disabled != nil && *c.Disabled {
		count, err := s.store.Query.CountProductMappingsForAccount(ctx, postgres.Int8Ptr(&glAccountID))
		if err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, exception.AttachedToProduct()
		}
	}
	if c.ParentID != nil && *c.ParentID == glAccountID {
		return nil, exception.SameParentAndID(glAccountID, *c.ParentID)
	}
	changes := map[string]any{}
	name := existing.Name
	if c.Name != "" && c.Name != existing.Name {
		changes["name"] = c.Name
		name = c.Name
	}
	glCode := existing.GlCode
	if c.GlCode != "" && c.GlCode != existing.GlCode {
		changes["glCode"] = c.GlCode
		glCode = c.GlCode
	}
	description := ""
	if existing.Description != "" {
		description = existing.Description
	}
	if cmd.HasParameter("description") {
		newDesc := cmd.ExtractString("description")
		if newDesc != description {
			changes["description"] = newDesc
			description = newDesc
		}
	}
	disabled := existing.Disabled != nil && *existing.Disabled
	if c.Disabled != nil && *c.Disabled != disabled {
		changes["disabled"] = *c.Disabled
		disabled = *c.Disabled
	}
	manual := existing.ManualEntriesAllowed != nil && *existing.ManualEntriesAllowed
	if c.ManualEntriesAllowed != nil && *c.ManualEntriesAllowed != manual {
		changes["manualEntriesAllowed"] = *c.ManualEntriesAllowed
		manual = *c.ManualEntriesAllowed
	}
	accountType := common.GLAccountTypeAsset
	if existing.Type != nil {
		if t, ok := common.GLAccountTypeFromInt(int(existing.Type.ID)); ok {
			accountType = t
		}
	}
	if c.Type != nil && int64(*c.Type) != int64(accountType) {
		changes["type"] = *c.Type
		if t, ok := common.GLAccountTypeFromInt(*c.Type); ok {
			accountType = t
		}
	}
	usage := int(common.GLAccountUsageHeader)
	if existing.Usage != nil {
		usage = int(existing.Usage.ID)
	}
	usageChanged := false
	if c.Usage != nil && *c.Usage != usage {
		changes["usage"] = *c.Usage
		usage = *c.Usage
		usageChanged = true
	}
	parentID := existing.ParentID
	parentChanged := false
	if cmd.HasParameter("parentId") {
		newParent := cmd.ExtractLong("parentId")
		if !sameInt64Ptr(newParent, parentID) {
			changes["parentId"] = newParent
			parentID = newParent
			parentChanged = true
		}
	}
	tagID := existing.TagID
	tagChanged := false
	if cmd.HasParameter("tagId") {
		newTag := cmd.ExtractLong("tagId")
		var existingTagID *int64
		if existing.TagID != nil {
			existingTagID = existing.TagID.ID
		}
		if !sameInt64Ptr(newTag, existingTagID) {
			changes["tagId"] = newTag
			tagID = nil
			if newTag != nil {
				id := *newTag
				tagID = common.CodeValueInstance(id, "")
			}
			tagChanged = true
		}
	}
	if usageChanged && usage == int(common.GLAccountUsageHeader) {
		count, err := s.store.Query.CountJournalEntriesForAccount(ctx, glAccountID)
		if err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, exception.InvalidUpdateTransactions(glAccountID)
		}
	}
	var newParent *data.GLAccountData
	if parentChanged && parentID != nil {
		newParent, err = s.RetrieveGLAccountById(ctx, *parentID, false)
		if err != nil {
			return nil, err
		}
		if newParent.Usage != nil && newParent.Usage.ID == int64(common.GLAccountUsageDetail) {
			return nil, exception.InvalidParent(*parentID)
		}
	}
	if tagChanged && tagID != nil {
		if err := s.validateTag(ctx, s.store.Query, *tagID.ID, accountType); err != nil {
			return nil, err
		}
	}
	hierarchy := parentHierarchy(existing)
	if parentChanged {
		if newParent != nil {
			hierarchy = parentHierarchy(newParent) + formatInt(glAccountID) + "."
		} else {
			hierarchy = "."
		}
	}
	var tagParam pgtype.Int4
	if c.TagID != nil && tagChanged {
		tagParam = postgres.Int4Ptr(intPtr(int(*c.TagID)))
	} else if existing.TagID != nil && !tagChanged {
		tagParam = postgres.Int4Ptr(intPtr(int(*existing.TagID.ID)))
	}
	var descParam pgtype.Text
	if description != "" {
		descParam = postgres.TextPtr(&description)
	}
	_, err = s.store.Query.UpdateGLAccount(ctx, postgres.UpdateGLAccountParams{
		ID:                          glAccountID,
		Name:                        name,
		ParentID:                    postgres.Int8Ptr(parentID),
		Hierarchy:                   postgres.TextPtr(&hierarchy),
		GlCode:                      glCode,
		Disabled:                    disabled,
		ManualJournalEntriesAllowed: manual,
		AccountUsage:                int16(usage),
		ClassificationEnum:          int16(accountType),
		TagID:                       tagParam,
		Description:                 descParam,
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) || strings.Contains(err.Error(), "acc_gl_code") {
			return nil, exception.Duplicate(glCode)
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &glAccountID, Changes: changes}, nil
}

func (s *GLAccountService) DeleteGLAccount(ctx context.Context, glAccountID int64) (*core.CommandProcessingResult, error) {
	existing, err := s.RetrieveGLAccountById(ctx, glAccountID, false)
	if err != nil {
		return nil, err
	}
	if existing.Usage != nil && existing.Usage.ID == int64(common.GLAccountUsageHeader) {
		count, err := s.store.Query.CountGLAccountChildren(ctx, postgres.Int8Ptr(&glAccountID))
		if err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, exception.InvalidDeleteHasChildren(glAccountID)
		}
	}
	count, err := s.store.Query.CountJournalEntriesForAccount(ctx, glAccountID)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.InvalidDeleteTransactions(glAccountID)
	}
	count, err = s.store.Query.CountProductMappingsForAccount(ctx, postgres.Int8Ptr(&glAccountID))
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.InvalidDeleteProductMapping(glAccountID)
	}
	if err := s.store.Query.DeleteGLAccount(ctx, glAccountID); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &glAccountID}, nil
}

func (s *GLAccountService) validateTag(ctx context.Context, q *postgres.Queries, tagID int64, accountType common.GLAccountType) error {
	codeName := common.TagCodeNameForAccountType(accountType)
	_, err := q.GetCodeValueByCodeNameAndID(ctx, postgres.GetCodeValueByCodeNameAndIDParams{
		CodeName: postgres.TextPtr(&codeName),
		ID:       int32(tagID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return exception.TagNotFound()
		}
		return err
	}
	return nil
}

func parentHierarchy(d *data.GLAccountData) string {
	// The row mapper stores hierarchy only internally; when the account has no
	// parent, the hierarchy is ".". For a child, derive it from the loaded row.
	if d.Hierarchy != "" {
		return d.Hierarchy
	}
	return "."
}

func mapGLAccountRow(row interface{}) data.GLAccountData {
	switch r := row.(type) {
	case postgres.GetGLAccountByIDRow:
		return mapGLAccountFields(r.ID, r.Name, r.ParentID, r.GlCode, r.Disabled, r.ManualJournalEntriesAllowed, r.AccountUsage,
			r.ClassificationEnum, r.Description, r.Hierarchy, r.TagID, r.TagName, r.OrganizationRunningBalance)
	case postgres.ListGLAccountsRow:
		return mapGLAccountFields(r.ID, r.Name, r.ParentID, r.GlCode, r.Disabled, r.ManualJournalEntriesAllowed, r.AccountUsage,
			r.ClassificationEnum, r.Description, r.Hierarchy, r.TagID, r.TagName, r.OrganizationRunningBalance)
	default:
		return data.GLAccountData{}
	}
}

func mapGLAccountFields(id int64, name string, parentID pgtype.Int8, glCode string, disabled, manual bool,
	usage int16, classification int16, description, hierarchy pgtype.Text, tagID pgtype.Int4, tagName pgtype.Text,
	running any) data.GLAccountData {
	idCopy := id
	d := data.GLAccountData{
		ID:                         &idCopy,
		Name:                       name,
		ParentID:                   postgres.Int64Value(parentID),
		GlCode:                     glCode,
		Disabled:                   boolPtr(disabled),
		ManualEntriesAllowed:       boolPtr(manual),
		Description:                postgres.StringValue(description),
		NameDecorated:              common.NameDecoratedFromHierarchy(postgres.StringValue(hierarchy), name),
		OrganizationRunningBalance: anyInt64Ptr(running),
		Hierarchy:                  postgres.StringValue(hierarchy),
	}
	if t, ok := common.GLAccountTypeFromInt(int(classification)); ok {
		opt := common.GLAccountTypeOption(t)
		d.Type = &opt
	}
	if u, ok := common.GLAccountUsageFromInt(int(usage)); ok {
		opt := common.GLAccountUsageOption(u)
		d.Usage = &opt
	}
	if tagID.Valid {
		d.TagID = common.CodeValueInstance(int64(tagID.Int32), postgres.StringValue(tagName))
	}
	return d
}

func anyInt64Ptr(v any) *int64 {
	if v == nil {
		return nil
	}
	switch x := v.(type) {
	case int64:
		return &x
	case int32:
		n := int64(x)
		return &n
	case float64:
		n := int64(x)
		return &n
	case pgtype.Int8:
		if x.Valid {
			n := x.Int64
			return &n
		}
	case string:
		n, err := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		if err == nil {
			return &n
		}
	}
	return nil
}

func intPtr(v int) *int       { return &v }
func strPtr(v string) *string { return &v }
func boolPtr(v bool) *bool    { return &v }

func formatInt(v int64) string {
	if v == 0 {
		return "0"
	}
	var digits []byte
	neg := v < 0
	if neg {
		v = -v
	}
	for v > 0 {
		digits = append([]byte{byte('0' + v%10)}, digits...)
		v /= 10
	}
	if neg {
		return "-" + string(digits)
	}
	return string(digits)
}

func sameInt64Ptr(a, b *int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}
