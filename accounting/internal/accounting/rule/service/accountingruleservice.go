package service

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/jbkolaka/fineract-go/accounting/pkg/accounting/common"
	glaccountdata "github.com/jbkolaka/fineract-go/accounting/internal/accounting/glaccount/data"
	glaccountservice "github.com/jbkolaka/fineract-go/accounting/internal/accounting/glaccount/service"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/rule/data"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/rule/exception"
	"github.com/jbkolaka/fineract-go/accounting/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var supportedParameters = map[string]bool{
	"id": true, "officeId": true, "accountToDebit": true, "accountToCredit": true,
	"name": true, "description": true, "systemDefined": true, "debitTags": true, "creditTags": true,
	"allowMultipleCreditEntries": true, "allowMultipleDebitEntries": true,
}

type AccountingRuleService struct {
	store            *postgres.Store
	glAccountService *glaccountservice.GLAccountService
}

func NewAccountingRuleService(store *postgres.Store, glAccountService *glaccountservice.GLAccountService) *AccountingRuleService {
	return &AccountingRuleService{store: store, glAccountService: glAccountService}
}

func (s *AccountingRuleService) RetrieveAllAccountingRules(ctx context.Context, hierarchySearchString string, includeAccounts bool) ([]data.AccountingRuleData, error) {
	var pattern pgtype.Text
	if hierarchySearchString != "" {
		pattern = postgres.TextPtr(&hierarchySearchString)
	}
	rows, err := s.store.Query.ListAccountingRules(ctx, pattern)
	if err != nil {
		return nil, err
	}
	out := make([]data.AccountingRuleData, 0, len(rows))
	for _, row := range rows {
		item := mapRuleRow(row.ID, row.Name, row.OfficeID, row.OfficeName, row.Description, row.SystemDefined,
			row.AllowMultipleDebits, row.AllowMultipleCredits,
			row.DebitAccountID, row.DebitAccountName, row.DebitAccountCode,
			row.CreditAccountID, row.CreditAccountName, row.CreditAccountCode)
		if err := s.populateAssociations(ctx, &item, includeAccounts); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, nil
}

func (s *AccountingRuleService) RetrieveAccountingRuleById(ctx context.Context, ruleID int64) (*data.AccountingRuleData, error) {
	row, err := s.store.Query.GetAccountingRuleByID(ctx, ruleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.NotFound(ruleID)
		}
		return nil, err
	}
	item := mapRuleRow(row.ID, row.Name, row.OfficeID, row.OfficeName, row.Description, row.SystemDefined,
		row.AllowMultipleDebits, row.AllowMultipleCredits,
		row.DebitAccountID, row.DebitAccountName, row.DebitAccountCode,
		row.CreditAccountID, row.CreditAccountName, row.CreditAccountCode)
	if item.CreditAccounts == nil {
		tags, err := s.listTags(ctx, ruleID, common.JournalEntryTypeCredit)
		if err != nil {
			return nil, err
		}
		item.CreditTags = tags
	}
	if item.DebitAccounts == nil {
		tags, err := s.listTags(ctx, ruleID, common.JournalEntryTypeDebit)
		if err != nil {
			return nil, err
		}
		item.DebitTags = tags
	}
	return &item, nil
}

func (s *AccountingRuleService) RetrieveTemplate(ctx context.Context, existing *data.AccountingRuleData) (*data.AccountingRuleData, error) {
	allowedAccounts := []glaccountdata.GLAccountData{}
	for _, accountType := range []common.GLAccountType{
		common.GLAccountTypeAsset, common.GLAccountTypeLiability, common.GLAccountTypeEquity,
		common.GLAccountTypeIncome, common.GLAccountTypeExpense,
	} {
		classification := int(accountType)
		usage := int(common.GLAccountUsageDetail)
		disabled := false
		list, err := s.glAccountService.RetrieveAllGLAccounts(ctx, &classification, "", &usage, nil, &disabled, false)
		if err != nil {
			return nil, err
		}
		allowedAccounts = append(allowedAccounts, list...)
	}
	offices, err := s.store.Query.ListOfficesForDropdown(ctx)
	if err != nil {
		return nil, err
	}
	allowedOffices := make([]common.OfficeData, 0, len(offices))
	for _, o := range offices {
		id := o.ID
		allowedOffices = append(allowedOffices, common.OfficeData{
			ID:            &id,
			Name:          o.Name,
			NameDecorated: common.NameDecoratedFromHierarchy(postgres.StringValue(o.Hierarchy), o.Name),
			Hierarchy:     postgres.StringValue(o.Hierarchy),
			ParentID:      postgres.Int64Value(o.ParentID),
		})
	}
	allowedTags, err := s.allTagOptions(ctx)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return &data.AccountingRuleData{
			AllowedOffices:          allowedOffices,
			AllowedAccounts:         allowedAccounts,
			AllowedCreditTagOptions: allowedTags,
			AllowedDebitTagOptions:  allowedTags,
		}, nil
	}
	out := *existing
	out.AllowedOffices = allowedOffices
	out.AllowedAccounts = allowedAccounts
	out.AllowedCreditTagOptions = allowedTags
	out.AllowedDebitTagOptions = allowedTags
	return &out, nil
}

func (s *AccountingRuleService) CreateAccountingRule(ctx context.Context, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := validateRule(cmd, true); err != nil {
		return nil, err
	}
	officeID := cmd.ExtractLong("officeId")
	if _, err := s.store.Query.GetOfficeByID(ctx, *officeID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.office.id.invalid",
				DefaultUserMessage:       "Office with identifier " + strconv.FormatInt(*officeID, 10) + " does not exist",
				Args:                     []any{*officeID},
			}
		}
		return nil, err
	}
	accountToDebitID := cmd.ExtractLong("accountToDebit")
	accountToCreditID := cmd.ExtractLong("accountToCredit")
	debitTags, debitTagsPresent := extractStringArray(cmd, "debitTags")
	creditTags, creditTagsPresent := extractStringArray(cmd, "creditTags")
	if (accountToDebitID != nil && debitTagsPresent) || (accountToDebitID == nil && !debitTagsPresent) {
		return nil, exception.Data("accountToDebit", "debitTags")
	}
	if (accountToCreditID != nil && creditTagsPresent) || (accountToCreditID == nil && !creditTagsPresent) {
		return nil, exception.Data("accountToCredit", "creditTags")
	}
	allowMultipleDebit := false
	allowMultipleCredit := false
	if accountToDebitID != nil {
		if _, err := s.glAccountService.RetrieveGLAccountById(ctx, *accountToDebitID, false); err != nil {
			return nil, err
		}
	} else {
		if err := s.validateTagIDs(ctx, s.store.Query, debitTags); err != nil {
			return nil, err
		}
		allowMultipleDebit = cmd.BooleanPrimitiveValueOfParameterNamed("allowMultipleDebitEntries")
	}
	if accountToCreditID != nil {
		if _, err := s.glAccountService.RetrieveGLAccountById(ctx, *accountToCreditID, false); err != nil {
			return nil, err
		}
	} else {
		if err := s.validateTagIDs(ctx, s.store.Query, creditTags); err != nil {
			return nil, err
		}
		allowMultipleCredit = cmd.BooleanPrimitiveValueOfParameterNamed("allowMultipleCreditEntries")
	}
	name := ptrIfNonEmpty(cmd.ExtractString("name"))
	description := ptrIfNonEmpty(cmd.ExtractString("description"))
	var id int64
	err := s.store.WithTx(ctx, func(q *postgres.Queries) error {
		var err error
		id, err = q.CreateAccountingRule(ctx, postgres.CreateAccountingRuleParams{
			Name:                 postgres.TextPtr(name),
			OfficeID:             postgres.Int8Ptr(officeID),
			DebitAccountID:       postgres.Int8Ptr(accountToDebitID),
			AllowMultipleDebits:  allowMultipleDebit,
			CreditAccountID:      postgres.Int8Ptr(accountToCreditID),
			AllowMultipleCredits: allowMultipleCredit,
			Description:          postgres.TextPtr(description),
		})
		if err != nil {
			return err
		}
		if debitTagsPresent {
			if err := s.insertTags(ctx, q, id, common.JournalEntryTypeDebit, debitTags); err != nil {
				return err
			}
		}
		if creditTagsPresent {
			if err := s.insertTags(ctx, q, id, common.JournalEntryTypeCredit, creditTags); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) || strings.Contains(err.Error(), "accounting_rule_name_unique") {
			return nil, exception.DuplicateName(cmd.ExtractString("name"))
		}
		if strings.Contains(err.Error(), "UNIQUE_ACCOUNT_RULE_TAGS") {
			return nil, exception.DuplicateTag()
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id, OfficeID: officeID}, nil
}

func (s *AccountingRuleService) UpdateAccountingRule(ctx context.Context, ruleID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := validateRule(cmd, false); err != nil {
		return nil, err
	}
	existing, err := s.RetrieveAccountingRuleById(ctx, ruleID)
	if err != nil {
		return nil, err
	}
	changes := map[string]any{}
	officeID := existing.OfficeID
	if cmd.HasParameter("officeId") {
		newOffice := cmd.ExtractLong("officeId")
		if newOffice != nil && !sameInt64(newOffice, existing.OfficeID) {
			if _, err := s.store.Query.GetOfficeByID(ctx, *newOffice); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return nil, &core.ResourceNotFoundException{
						GlobalisationMessageCode: "error.msg.office.id.invalid",
						DefaultUserMessage:       "Office with identifier " + strconv.FormatInt(*newOffice, 10) + " does not exist",
						Args:                     []any{*newOffice},
					}
				}
				return nil, err
			}
			changes["officeId"] = *newOffice
			officeID = newOffice
		}
	}
	name := ptrIfNonEmpty(existing.Name)
	if cmd.HasParameter("name") {
		newName := cmd.ExtractString("name")
		if newName != existing.Name {
			changes["name"] = newName
			name = ptrIfNonEmpty(newName)
		}
	}
	description := ptrIfNonEmpty(existing.Description)
	if cmd.HasParameter("description") {
		newDescription := cmd.ExtractString("description")
		if newDescription != existing.Description {
			changes["description"] = newDescription
			description = ptrIfNonEmpty(newDescription)
		}
	}
	systemDefined := existing.SystemDefined
	if cmd.HasParameter("systemDefined") {
		if newBool := cmd.ExtractBoolean("systemDefined"); newBool != nil && *newBool != systemDefined {
			changes["systemDefined"] = *newBool
			systemDefined = *newBool
		}
	}
	allowMultipleDebit := existing.AllowMultipleDebitEntries
	allowMultipleCredit := existing.AllowMultipleCreditEntries
	debitAccountID := existingAccountID(existing.DebitAccounts)
	creditAccountID := existingAccountID(existing.CreditAccounts)
	if existing.DebitAccounts != nil {
		debitAccountID = existing.DebitAccounts[0].ID
	}
	if existing.CreditAccounts != nil {
		creditAccountID = existing.CreditAccounts[0].ID
	}
	if cmd.HasParameter("allowMultipleDebitEntries") && debitAccountID == nil {
		if newBool := cmd.ExtractBoolean("allowMultipleDebitEntries"); newBool != nil && *newBool != allowMultipleDebit {
			changes["allowMultipleDebitEntries"] = *newBool
			allowMultipleDebit = *newBool
		}
	}
	if cmd.HasParameter("allowMultipleCreditEntries") && creditAccountID == nil {
		if newBool := cmd.ExtractBoolean("allowMultipleCreditEntries"); newBool != nil && *newBool != allowMultipleCredit {
			changes["allowMultipleCreditEntries"] = *newBool
			allowMultipleCredit = *newBool
		}
	}
	accountToDebit := cmd.ExtractLong("accountToDebit")
	if accountToDebit != nil && !sameInt64(accountToDebit, debitAccountID) {
		if _, err := s.glAccountService.RetrieveGLAccountById(ctx, *accountToDebit, false); err != nil {
			return nil, err
		}
		changes["accountToDebit"] = *accountToDebit
		debitAccountID = accountToDebit
	}
	accountToCredit := cmd.ExtractLong("accountToCredit")
	if accountToCredit != nil && !sameInt64(accountToCredit, creditAccountID) {
		if _, err := s.glAccountService.RetrieveGLAccountById(ctx, *accountToCredit, false); err != nil {
			return nil, err
		}
		changes["accountToCredit"] = *accountToCredit
		creditAccountID = accountToCredit
	}
	debitTags, debitTagsPresent := extractStringArray(cmd, "debitTags")
	creditTags, creditTagsPresent := extractStringArray(cmd, "creditTags")
	if debitTagsPresent && accountToDebit != nil {
		return nil, exception.Data("accountToDebit", "debitTags")
	}
	if creditTagsPresent && accountToCredit != nil {
		return nil, exception.Data("accountToCredit", "creditTags")
	}
	var tagsToAddDebit, tagsToAddCredit []string
	var removedDebit, removedCredit []int64
	if debitTagsPresent && len(debitTags) > 0 {
		var adds []string
		var removes []int64
		adds, removes, err = diffTags(ctx, s.store.Query, ruleID, common.JournalEntryTypeDebit, debitTags)
		if err != nil {
			return nil, err
		}
		tagsToAddDebit = adds
		removedDebit = removes
		if len(adds) > 0 {
			debitAccountID = nil
			if cmd.BooleanPrimitiveValueOfParameterNamed("allowMultipleDebitEntries") {
				allowMultipleDebit = true
			}
			changes["debitTags"] = adds
		}
	}
	if creditTagsPresent && len(creditTags) > 0 {
		var adds []string
		var removes []int64
		adds, removes, err = diffTags(ctx, s.store.Query, ruleID, common.JournalEntryTypeCredit, creditTags)
		if err != nil {
			return nil, err
		}
		tagsToAddCredit = adds
		removedCredit = removes
		if len(adds) > 0 {
			creditAccountID = nil
			if cmd.BooleanPrimitiveValueOfParameterNamed("allowMultipleCreditEntries") {
				allowMultipleCredit = true
			}
			changes["creditTags"] = adds
		}
	}
	if accountToDebit != nil && len(changes) > 0 {
		if _, ok := changes["accountToDebit"]; ok {
			removedDebit, err = existingTagIDs(ctx, s.store.Query, ruleID, common.JournalEntryTypeDebit)
			if err != nil {
				return nil, err
			}
		}
	}
	if accountToCredit != nil && len(changes) > 0 {
		if _, ok := changes["accountToCredit"]; ok {
			removedCredit, err = existingTagIDs(ctx, s.store.Query, ruleID, common.JournalEntryTypeCredit)
			if err != nil {
				return nil, err
			}
		}
	}
	err = s.store.WithTx(ctx, func(q *postgres.Queries) error {
		if _, err := q.UpdateAccountingRule(ctx, postgres.UpdateAccountingRuleParams{
			ID:                   ruleID,
			Name:                 postgres.TextPtr(name),
			OfficeID:             postgres.Int8Ptr(officeID),
			DebitAccountID:       postgres.Int8Ptr(debitAccountID),
			AllowMultipleDebits:  allowMultipleDebit,
			CreditAccountID:      postgres.Int8Ptr(creditAccountID),
			AllowMultipleCredits: allowMultipleCredit,
			Description:          postgres.TextPtr(description),
		}); err != nil {
			return err
		}
		for _, id := range removedDebit {
			if err := q.DeleteAccountingRuleTag(ctx, id); err != nil {
				return err
			}
		}
		for _, id := range removedCredit {
			if err := q.DeleteAccountingRuleTag(ctx, id); err != nil {
				return err
			}
		}
		if err := s.insertTags(ctx, q, ruleID, common.JournalEntryTypeDebit, tagsToAddDebit); err != nil {
			return err
		}
		if err := s.insertTags(ctx, q, ruleID, common.JournalEntryTypeCredit, tagsToAddCredit); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) || strings.Contains(err.Error(), "accounting_rule_name_unique") {
			return nil, exception.DuplicateName(cmd.ExtractString("name"))
		}
		if strings.Contains(err.Error(), "UNIQUE_ACCOUNT_RULE_TAGS") {
			return nil, exception.DuplicateTag()
		}
		return nil, err
	}
	_ = systemDefined
	return &core.CommandProcessingResult{ResourceID: &ruleID, Changes: changes}, nil
}

func (s *AccountingRuleService) DeleteAccountingRule(ctx context.Context, ruleID int64) (*core.CommandProcessingResult, error) {
	if _, err := s.RetrieveAccountingRuleById(ctx, ruleID); err != nil {
		return nil, err
	}
	if err := s.store.Query.DeleteAccountingRule(ctx, ruleID); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &ruleID}, nil
}

func (s *AccountingRuleService) populateAssociations(ctx context.Context, rule *data.AccountingRuleData, includeAccounts bool) error {
	if rule.CreditAccounts == nil {
		if includeAccounts {
			accounts, err := s.accountsByTag(ctx, rule.ID, common.JournalEntryTypeCredit)
			if err != nil {
				return err
			}
			rule.CreditAccounts = accounts
		} else {
			tags, err := s.listTags(ctx, *rule.ID, common.JournalEntryTypeCredit)
			if err != nil {
				return err
			}
			rule.CreditTags = tags
		}
	}
	if rule.DebitAccounts == nil {
		if includeAccounts {
			accounts, err := s.accountsByTag(ctx, rule.ID, common.JournalEntryTypeDebit)
			if err != nil {
				return err
			}
			rule.DebitAccounts = accounts
		} else {
			tags, err := s.listTags(ctx, *rule.ID, common.JournalEntryTypeDebit)
			if err != nil {
				return err
			}
			rule.DebitTags = tags
		}
	}
	return nil
}

func (s *AccountingRuleService) accountsByTag(ctx context.Context, ruleID *int64, entryType common.JournalEntryType) ([]glaccountdata.GLAccountDataForLookup, error) {
	if ruleID == nil {
		return nil, nil
	}
	rows, err := s.store.Query.ListAccountsByRuleAndType(ctx, postgres.ListAccountsByRuleAndTypeParams{
		ID:          *ruleID,
		AccTypeEnum: int16(entryType),
	})
	if err != nil {
		return nil, err
	}
	out := make([]glaccountdata.GLAccountDataForLookup, 0, len(rows))
	for _, row := range rows {
		id := row.ID
		out = append(out, glaccountdata.GLAccountDataForLookup{ID: &id, Name: row.Name, GlCode: row.GlCode})
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

func (s *AccountingRuleService) listTags(ctx context.Context, ruleID int64, entryType common.JournalEntryType) ([]data.AccountingTagRuleData, error) {
	rows, err := s.store.Query.ListAccountingRuleTags(ctx, postgres.ListAccountingRuleTagsParams{
		AccRuleID:   ruleID,
		AccTypeEnum: int16(entryType),
	})
	if err != nil {
		return nil, err
	}
	out := make([]data.AccountingTagRuleData, 0, len(rows))
	for _, row := range rows {
		id := row.ID
		opt := common.JournalEntryTypeOption(entryType)
		out = append(out, data.AccountingTagRuleData{
			ID:              &id,
			Tag:             common.CodeValueInstance(int64(row.TagID), postgres.StringValue(row.CodeValue)),
			TransactionType: &opt,
		})
	}
	return out, nil
}

func (s *AccountingRuleService) validateTagIDs(ctx context.Context, q *postgres.Queries, tags []string) error {
	for _, tag := range tags {
		id, err := strconv.ParseInt(strings.TrimSpace(tag), 10, 64)
		if err != nil {
			return &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
				core.ParameterErrorWithValue("validation.msg.AccountingRule.debitTags.not.a.number", "The parameter `debitTags` must be a number.", "debitTags", tag),
			}}
		}
		if _, err := q.GetCodeValueByID(ctx, int32(id)); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return exception.CodeValueNotFound(id)
			}
			return err
		}
	}
	return nil
}

func (s *AccountingRuleService) insertTags(ctx context.Context, q *postgres.Queries, ruleID int64, entryType common.JournalEntryType, tags []string) error {
	for _, tag := range tags {
		id, err := strconv.ParseInt(strings.TrimSpace(tag), 10, 64)
		if err != nil {
			return err
		}
		if _, err := q.CreateAccountingRuleTag(ctx, postgres.CreateAccountingRuleTagParams{
			AccRuleID:   ruleID,
			TagID:       int32(id),
			AccTypeEnum: int16(entryType),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *AccountingRuleService) allTagOptions(ctx context.Context) ([]common.CodeValueData, error) {
	out := []common.CodeValueData{}
	for _, codeName := range []string{
		common.AssetAccountTagsCodeName, common.LiabilityAccountTagsCodeName,
		common.EquityAccountTagsCodeName, common.IncomeAccountTagsCodeName, common.ExpenseAccountTagsCodeName,
	} {
		name := codeName
		rows, err := s.store.Query.ListCodeValuesByCodeName(ctx, postgres.TextPtr(&name))
		if err != nil {
			return nil, err
		}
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
	}
	return out, nil
}

func diffTags(ctx context.Context, q *postgres.Queries, ruleID int64, entryType common.JournalEntryType, incoming []string) ([]string, []int64, error) {
	rows, err := q.ListAccountingRuleTags(ctx, postgres.ListAccountingRuleTagsParams{AccRuleID: ruleID, AccTypeEnum: int16(entryType)})
	if err != nil {
		return nil, nil, err
	}
	existing := map[string]int64{}
	for _, row := range rows {
		existing[strconv.FormatInt(int64(row.TagID), 10)] = row.ID
	}
	incomingSet := map[string]bool{}
	for _, t := range incoming {
		incomingSet[strings.TrimSpace(t)] = true
	}
	var toAdd []string
	for t := range incomingSet {
		if _, ok := existing[t]; !ok {
			toAdd = append(toAdd, t)
		}
	}
	var toRemove []int64
	for t, id := range existing {
		if !incomingSet[t] {
			toRemove = append(toRemove, id)
		}
	}
	return toAdd, toRemove, nil
}

func existingTagIDs(ctx context.Context, q *postgres.Queries, ruleID int64, entryType common.JournalEntryType) ([]int64, error) {
	rows, err := q.ListAccountingRuleTags(ctx, postgres.ListAccountingRuleTagsParams{AccRuleID: ruleID, AccTypeEnum: int16(entryType)})
	if err != nil {
		return nil, err
	}
	out := make([]int64, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.ID)
	}
	return out, nil
}

func validateRule(cmd *core.JsonCommand, create bool) error {
	if err := cmd.CheckForUnsupportedParameters(supportedParameters); err != nil {
		return err
	}
	v := core.NewDataValidatorBuilder(nil).Resource("AccountingRule")
	accountToDebit := cmd.ExtractLong("accountToDebit")
	accountToCredit := cmd.ExtractLong("accountToCredit")
	officeID := cmd.ExtractLong("officeId")
	if create {
		v.Reset().Parameter("accountToDebit").Value(accountToDebit).IgnoreIfNull().IntegerGreaterThanZero()
		v.Reset().Parameter("accountToCredit").Value(accountToCredit).IgnoreIfNull().IntegerGreaterThanZero()
		v.Reset().Parameter("officeId").Value(officeID).NotNull().IntegerGreaterThanZero()
		v.Reset().Parameter("name").Value(cmd.ExtractString("name")).NotBlank().NotExceedingLengthOf(100)
	} else {
		if cmd.HasParameter("accountToDebit") && accountToDebit != nil {
			v.Reset().Parameter("accountToDebit").Value(accountToDebit).IntegerGreaterThanZero()
		}
		if cmd.HasParameter("accountToCredit") && accountToCredit != nil {
			v.Reset().Parameter("accountToCredit").Value(accountToCredit).IntegerGreaterThanZero()
		}
		if officeID != nil {
			v.Reset().Parameter("officeId").Value(officeID).IntegerGreaterThanZero()
		}
		if cmd.HasParameter("name") && cmd.Value["name"] != nil {
			v.Reset().Parameter("name").Value(cmd.ExtractString("name")).NotBlank().NotExceedingLengthOf(100)
		}
	}
	if desc := stringValueIfPresent(cmd, "description"); desc != nil {
		v.Reset().Parameter("description").Value(*desc).NotExceedingLengthOf(500)
	}
	debitTags, debitPresent := extractStringArray(cmd, "debitTags")
	creditTags, creditPresent := extractStringArray(cmd, "creditTags")
	if debitPresent {
		if len(debitTags) == 0 {
			v.Reset().Parameter("debitTags").Value(debitTags).FailWithExactCodeAndMessage(
				"validation.msg.AccountingRule.debitTags.cannot.be.empty",
				"The parameter `debitTags` cannot be empty. You must select at least one.", "debitTags")
		}
		for _, tag := range debitTags {
			v.Reset().Parameter("debitTags").Value(tag).NotBlank().LongGreaterThanZero()
		}
	}
	if creditPresent {
		if len(creditTags) == 0 {
			v.Reset().Parameter("creditTags").Value(creditTags).FailWithExactCodeAndMessage(
				"validation.msg.AccountingRule.creditTags.cannot.be.empty",
				"The parameter `creditTags` cannot be empty. You must select at least one.", "creditTags")
		}
		for _, tag := range creditTags {
			v.Reset().Parameter("creditTags").Value(tag).NotBlank().LongGreaterThanZero()
		}
	}
	if create {
		if !creditPresent && accountToCredit == nil {
			v.Reset().Parameter("accountToCredit").Value(accountToCredit).FailWithExactCodeAndMessage(
				"validation.msg.accountToCredit.or.creditTags.required",
				"The parameter accountToCredit orcreditTags required", "accountToCredit,creditTags", "accountToCredit", "creditTags")
		}
		if !debitPresent && accountToDebit == nil {
			v.Reset().Parameter("accountToDebit").Value(accountToDebit).FailWithExactCodeAndMessage(
				"validation.msg.accountToDebit.or.debitTags.required",
				"The parameter accountToDebit ordebitTags required", "accountToDebit,debitTags", "accountToDebit", "debitTags")
		}
	}
	for _, param := range []string{"allowMultipleCreditEntries", "allowMultipleDebitEntries"} {
		if cmd.HasParameter(param) {
			if cmd.ExtractBoolean(param) == nil {
				v.Reset().Parameter(param).Value(cmd.Value[param]).FailWithExactCodeAndMessage(
					"validation.msg.AccountingRule."+param+".cannot.be.blank",
					"The parameter `"+param+"` cannot be blank.", param)
			}
		}
	}
	if v.HasError() {
		return &core.PlatformApiDataValidationException{Errors: v.DataValidationErrors}
	}
	return nil
}

func extractStringArray(cmd *core.JsonCommand, name string) ([]string, bool) {
	raw, ok := cmd.Value[name]
	if !ok || raw == nil {
		return nil, false
	}
	arr, ok := raw.([]any)
	if !ok {
		return nil, false
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		switch v := item.(type) {
		case string:
			out = append(out, v)
		case float64:
			out = append(out, strconv.FormatFloat(v, 'f', -1, 64))
		default:
			out = append(out, "")
		}
	}
	return out, true
}

func stringValueIfPresent(cmd *core.JsonCommand, name string) *string {
	if !cmd.HasParameter(name) || cmd.Value[name] == nil {
		return nil
	}
	s := cmd.ExtractString(name)
	return &s
}

func ptrIfNonEmpty(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func mapRuleRow(id int64, name pgtype.Text, officeID pgtype.Int8, officeName pgtype.Text, description pgtype.Text,
	systemDefined, allowMultipleDebits, allowMultipleCredits bool,
	debitID pgtype.Int8, debitName, debitCode pgtype.Text,
	creditID pgtype.Int8, creditName, creditCode pgtype.Text) data.AccountingRuleData {
	idCopy := id
	out := data.AccountingRuleData{
		ID:                         &idCopy,
		OfficeID:                   postgres.Int64Value(officeID),
		OfficeName:                 postgres.StringValue(officeName),
		Name:                       postgres.StringValue(name),
		Description:                postgres.StringValue(description),
		SystemDefined:              systemDefined,
		AllowMultipleDebitEntries:  allowMultipleDebits,
		AllowMultipleCreditEntries: allowMultipleCredits,
	}
	if debitID.Valid {
		did := debitID.Int64
		out.DebitAccounts = []glaccountdata.GLAccountDataForLookup{{ID: &did, Name: postgres.StringValue(debitName), GlCode: postgres.StringValue(debitCode)}}
	}
	if creditID.Valid {
		cid := creditID.Int64
		out.CreditAccounts = []glaccountdata.GLAccountDataForLookup{{ID: &cid, Name: postgres.StringValue(creditName), GlCode: postgres.StringValue(creditCode)}}
	}
	return out
}

func sameInt64(a, b *int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func existingAccountID(accounts []glaccountdata.GLAccountDataForLookup) *int64 {
	if len(accounts) == 0 {
		return nil
	}
	return accounts[0].ID
}
