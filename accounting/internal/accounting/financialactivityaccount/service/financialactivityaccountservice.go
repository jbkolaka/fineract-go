package service

import (
	"context"
	"errors"

	"github.com/jbkolaka/fineract-go/accounting/pkg/accounting/common"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/financialactivityaccount/data"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/financialactivityaccount/exception"
	glaccountdata "github.com/jbkolaka/fineract-go/accounting/internal/accounting/glaccount/data"
	glaccountservice "github.com/jbkolaka/fineract-go/accounting/internal/accounting/glaccount/service"
	"github.com/jbkolaka/fineract-go/accounting/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jackc/pgx/v5"
)

var supportedParameters = map[string]bool{"financialActivityId": true, "glAccountId": true}

type FinancialActivityAccountService struct {
	store            *postgres.Store
	glAccountService *glaccountservice.GLAccountService
}

func NewFinancialActivityAccountService(store *postgres.Store, glAccountService *glaccountservice.GLAccountService) *FinancialActivityAccountService {
	return &FinancialActivityAccountService{store: store, glAccountService: glAccountService}
}

func (s *FinancialActivityAccountService) RetrieveAll(ctx context.Context) ([]data.FinancialActivityAccountData, error) {
	rows, err := s.store.Query.ListFinancialActivityAccounts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]data.FinancialActivityAccountData, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapFinancialActivityRow(row.ID, row.FinancialActivityType, row.GlAccountID, row.GlAccountName, row.GlAccountCode))
	}
	return out, nil
}

func (s *FinancialActivityAccountService) Retrieve(ctx context.Context, mappingID int64, template bool) (*data.FinancialActivityAccountData, error) {
	row, err := s.store.Query.GetFinancialActivityAccountByID(ctx, mappingID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, exception.NotFound(mappingID)
		}
		return nil, err
	}
	item := mapFinancialActivityRow(row.ID, row.FinancialActivityType, row.GlAccountID, row.GlAccountName, row.GlAccountCode)
	if template {
		return s.AddTemplateDetails(ctx, &item)
	}
	return &item, nil
}

func (s *FinancialActivityAccountService) GetFinancialActivityAccountTemplate(ctx context.Context) (*data.FinancialActivityAccountData, error) {
	return s.AddTemplateDetails(ctx, &data.FinancialActivityAccountData{})
}

func (s *FinancialActivityAccountService) AddTemplateDetails(ctx context.Context, existing *data.FinancialActivityAccountData) (*data.FinancialActivityAccountData, error) {
	out := *existing
	options := map[string][]glaccountdata.GLAccountData{}
	addOptions := func(key string, accountType common.GLAccountType) error {
		classification := int(accountType)
		usage := int(common.GLAccountUsageDetail)
		disabled := false
		list, err := s.glAccountService.RetrieveAllGLAccounts(ctx, &classification, "", &usage, nil, &disabled, false)
		if err != nil {
			return err
		}
		if len(list) > 0 {
			options[key] = list
		}
		return nil
	}
	if err := addOptions("assetAccountOptions", common.GLAccountTypeAsset); err != nil {
		return nil, err
	}
	if err := addOptions("incomeAccountOptions", common.GLAccountTypeIncome); err != nil {
		return nil, err
	}
	if err := addOptions("expenseAccountOptions", common.GLAccountTypeExpense); err != nil {
		return nil, err
	}
	if err := addOptions("liabilityAccountOptions", common.GLAccountTypeLiability); err != nil {
		return nil, err
	}
	if err := addOptions("equityAccountOptions", common.GLAccountTypeEquity); err != nil {
		return nil, err
	}
	out.GlAccountOptions = options
	activities := make([]data.FinancialActivityData, 0, len(common.AllFinancialActivities()))
	for _, fa := range common.AllFinancialActivities() {
		activities = append(activities, data.FinancialActivityData{
			ID:                  fa.ID,
			Name:                fa.Code,
			MappedGLAccountType: fa.MappedGLAccountType.String(),
		})
	}
	out.FinancialActivityOptions = activities
	return &out, nil
}

func (s *FinancialActivityAccountService) Create(ctx context.Context, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := cmd.CheckForUnsupportedParameters(supportedParameters); err != nil {
		return nil, err
	}
	req := data.FinancialActivityAccRequest{
		FinancialActivityID: cmd.ExtractLong("financialActivityId"),
		GlAccountID:         cmd.ExtractLong("glAccountId"),
	}
	if err := validateCreate(req); err != nil {
		return nil, err
	}
	glAccount, err := s.glAccountService.RetrieveGLAccountById(ctx, *req.GlAccountID, false)
	if err != nil {
		return nil, err
	}
	activity, _ := common.FinancialActivityFromInt(int(*req.FinancialActivityID))
	if err := validateMapping(activity, glAccount); err != nil {
		return nil, err
	}
	id, err := s.store.Query.CreateFinancialActivityAccount(ctx, postgres.CreateFinancialActivityAccountParams{
		GlAccountID:           *req.GlAccountID,
		FinancialActivityType: int16(*req.FinancialActivityID),
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) || contains(err.Error(), "financial_activity_type") {
			return nil, exception.Duplicate(int(*req.FinancialActivityID))
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *FinancialActivityAccountService) Update(ctx context.Context, mappingID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := cmd.CheckForUnsupportedParameters(supportedParameters); err != nil {
		return nil, err
	}
	req := data.FinancialActivityAccRequest{
		FinancialActivityID: cmd.ExtractLong("financialActivityId"),
		GlAccountID:         cmd.ExtractLong("glAccountId"),
	}
	if err := validateUpdate(cmd, req); err != nil {
		return nil, err
	}
	existing, err := s.Retrieve(ctx, mappingID, false)
	if err != nil {
		return nil, err
	}
	existingAccountID := int64(0)
	if existing.GlAccountData != nil && existing.GlAccountData.ID != nil {
		existingAccountID = *existing.GlAccountData.ID
	}
	existingActivityID := 0
	if existing.FinancialActivityData != nil {
		existingActivityID = existing.FinancialActivityData.ID
	}
	changes := map[string]any{}
	newAccountID := existingAccountID
	newActivityID := existingActivityID
	if cmd.HasParameter("glAccountId") && req.GlAccountID != nil && *req.GlAccountID != existingAccountID {
		changes["glAccountId"] = *req.GlAccountID
		newAccountID = *req.GlAccountID
	}
	if cmd.HasParameter("financialActivityId") && req.FinancialActivityID != nil && int(*req.FinancialActivityID) != existingActivityID {
		changes["financialActivityId"] = *req.FinancialActivityID
		newActivityID = int(*req.FinancialActivityID)
	}
	if len(changes) == 0 {
		return &core.CommandProcessingResult{ResourceID: &mappingID}, nil
	}
	glAccount, err := s.glAccountService.RetrieveGLAccountById(ctx, newAccountID, false)
	if err != nil {
		return nil, err
	}
	activity, ok := common.FinancialActivityFromInt(newActivityID)
	if !ok {
		return nil, validateActivityError(req.FinancialActivityID)
	}
	if err := validateMapping(activity, glAccount); err != nil {
		return nil, err
	}
	if _, err := s.store.Query.UpdateFinancialActivityAccount(ctx, postgres.UpdateFinancialActivityAccountParams{
		ID:                    mappingID,
		GlAccountID:           newAccountID,
		FinancialActivityType: int16(newActivityID),
	}); err != nil {
		if postgres.IsUniqueViolation(err) || contains(err.Error(), "financial_activity_type") {
			return nil, exception.Duplicate(newActivityID)
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &mappingID, Changes: changes}, nil
}

func (s *FinancialActivityAccountService) Delete(ctx context.Context, mappingID int64) (*core.CommandProcessingResult, error) {
	if _, err := s.Retrieve(ctx, mappingID, false); err != nil {
		return nil, err
	}
	if err := s.store.Query.DeleteFinancialActivityAccount(ctx, mappingID); err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &mappingID}, nil
}

func validateCreate(req data.FinancialActivityAccRequest) error {
	v := core.NewDataValidatorBuilder(nil).Resource("financialactivityaccount")
	if req.FinancialActivityID == nil {
		v.Reset().Parameter("financialActivityId").Value(req.FinancialActivityID).NotNull()
	} else if _, ok := common.FinancialActivityFromInt(int(*req.FinancialActivityID)); !ok {
		return validateActivityError(req.FinancialActivityID)
	}
	v.Reset().Parameter("glAccountId").Value(req.GlAccountID).NotNull().IntegerGreaterThanZero()
	if v.HasError() {
		return &core.PlatformApiDataValidationException{Errors: v.DataValidationErrors}
	}
	return nil
}

func validateUpdate(cmd *core.JsonCommand, req data.FinancialActivityAccRequest) error {
	if cmd.HasParameter("financialActivityId") && req.FinancialActivityID != nil {
		if _, ok := common.FinancialActivityFromInt(int(*req.FinancialActivityID)); !ok {
			return validateActivityError(req.FinancialActivityID)
		}
	}
	if cmd.HasParameter("glAccountId") && req.GlAccountID != nil {
		v := core.NewDataValidatorBuilder(nil).Resource("financialactivityaccount")
		v.Reset().Parameter("glAccountId").Value(req.GlAccountID).IntegerGreaterThanZero()
		if v.HasError() {
			return &core.PlatformApiDataValidationException{Errors: v.DataValidationErrors}
		}
	}
	return nil
}

func validateActivityError(id *int64) error {
	values := "100, 200, 101, 102, 300, 103, 201"
	v := core.NewDataValidatorBuilder(nil).Resource("financialactivityaccount")
	v.Reset().Parameter("financialActivityId").Value(id)
	v.FailWithExactCodeAndMessage("validation.msg.financialactivityaccount.financialActivityId.is.not.one.of.expected.enumerations",
		"The parameter `financialActivityId` must be one of [ "+values+" ] .", values)
	return &core.PlatformApiDataValidationException{Errors: v.DataValidationErrors}
}

func validateMapping(activity common.FinancialActivity, glAccount *glaccountdata.GLAccountData) error {
	if glAccount.Type == nil || glAccount.Type.ID != int64(activity.MappedGLAccountType) {
		return exception.Invalid(activity, glAccount.Name, glAccount.GlCode)
	}
	return nil
}

func mapFinancialActivityRow(id int64, activityType int16, glAccountID int64, glAccountName, glAccountCode string) data.FinancialActivityAccountData {
	out := data.FinancialActivityAccountData{
		ID: &id,
		GlAccountData: &glaccountdata.GLAccountData{
			ID:     &glAccountID,
			Name:   glAccountName,
			GlCode: glAccountCode,
		},
	}
	if activity, ok := common.FinancialActivityFromInt(int(activityType)); ok {
		out.FinancialActivityData = &data.FinancialActivityData{
			ID:                  activity.ID,
			Name:                activity.Code,
			MappedGLAccountType: activity.MappedGLAccountType.String(),
		}
	}
	return out
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
