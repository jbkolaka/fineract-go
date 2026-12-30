package domain

import (
	"strings"
	"time"

	cachedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/domain"
	configurationconstants "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/constants"
	configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"
	loandomain "github.com/jbkolaka/fineract-go/fineract-common/internal/portfolio/loanaccount/domain"
	userdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/useradministration/domain"
	userexception "github.com/jbkolaka/fineract-go/fineract-common/internal/useradministration/exception"
)

// ConfigurationDomainServiceJpa implements ConfigurationDomainService.
type ConfigurationDomainServiceJpa struct {
	permissionRepository          userdomain.PermissionRepository
	globalConfigurationRepository *GlobalConfigurationRepositoryWrapper
	cacheTypeRepository           cachedomain.PlatformCacheRepository
}

func NewConfigurationDomainServiceJpa(
	permissionRepository userdomain.PermissionRepository,
	globalConfigurationRepository *GlobalConfigurationRepositoryWrapper,
	cacheTypeRepository cachedomain.PlatformCacheRepository,
) *ConfigurationDomainServiceJpa {
	return &ConfigurationDomainServiceJpa{
		permissionRepository:          permissionRepository,
		globalConfigurationRepository: globalConfigurationRepository,
		cacheTypeRepository:           cacheTypeRepository,
	}
}

var _ ConfigurationDomainService = (*ConfigurationDomainServiceJpa)(nil)

func (s *ConfigurationDomainServiceJpa) IsMakerCheckerEnabledForTask(taskPermissionCode string) bool {
	if strings.TrimSpace(taskPermissionCode) == "" {
		panic(userexception.NewPermissionNotFoundException(taskPermissionCode))
	}
	property := s.getGlobalConfigurationPropertyData(configurationconstants.MakerChecker)
	if property.IsEnabled() {
		thisTask, err := s.permissionRepository.FindOneByCode(taskPermissionCode)
		if err != nil {
			panic(err)
		}
		if thisTask == nil {
			panic(userexception.NewPermissionNotFoundException(taskPermissionCode))
		}
		return thisTask.HasMakerCheckerEnabled()
	}
	return false
}

func (s *ConfigurationDomainServiceJpa) GetAllowedLoanStatusesForExternalAssetTransfer() []loandomain.LoanStatus {
	return s.resolveAllLoanStatuses(AllowedLoanStatusesForExternalAssetTransferAllowedValues)
}

func (s *ConfigurationDomainServiceJpa) GetAllowedLoanStatusesOfDelayedSettlementForExternalAssetTransfer() []loandomain.LoanStatus {
	return s.resolveAllLoanStatuses(AllowedLoanStatusesOfDelayedSettlementForExternalAssetTransferAllowedValues)
}

func (s *ConfigurationDomainServiceJpa) IsSameMakerCheckerEnabled() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.EnableSameMakerChecker).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsAmazonS3Enabled() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.AmazonS3).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsRescheduleFutureRepaymentsEnabled() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.RescheduleFutureRepayments)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsRescheduleRepaymentsOnHolidaysEnabled() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.RescheduleRepaymentsOnHolidays)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) AllowTransactionsOnHolidayEnabled() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.AllowTransactionsOnHoliday)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) AllowTransactionsOnNonWorkingDayEnabled() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.AllowTransactionsOnNonWorkingDay)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsConstraintApproachEnabledForDatatables() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.ConstraintApproachForDatatables)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsEhcacheEnabled() bool {
	cache, err := s.cacheTypeRepository.FindByID(1)
	if err != nil {
		panic(err)
	}
	if cache == nil {
		panic("cache type not found")
	}
	return cache.IsEhcacheEnabled()
}

func (s *ConfigurationDomainServiceJpa) UpdateCache(cacheType cachedomain.CacheType) error {
	cache, err := s.cacheTypeRepository.FindByID(1)
	if err != nil {
		return err
	}
	if cache != nil {
		cache.SetCacheType(&cacheTypeValue)
		_, err := s.cacheTypeRepository.Save(cache)
		return err
	}
	return nil
}

func (s *ConfigurationDomainServiceJpa) RetrievePenaltyWaitPeriod() int64 {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.PenaltyWaitPeriod)
	return derefInt64(property.Value)
}

func (s *ConfigurationDomainServiceJpa) RetrieveGraceOnPenaltyPostingPeriod() int64 {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.GraceOnPenaltyPosting)
	return derefInt64(property.Value)
}

func (s *ConfigurationDomainServiceJpa) IsPasswordForcedResetEnable() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.ForcePasswordResetDays)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) RetrievePasswordLiveTime() int64 {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.ForcePasswordResetDays)
	return derefInt64(property.Value)
}

func (s *ConfigurationDomainServiceJpa) RetrieveOpeningBalancesContraAccount() int64 {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.OfficeOpeningBalancesContraAccount)
	return derefInt64(property.Value)
}

func (s *ConfigurationDomainServiceJpa) IsSavingsInterestPostingAtCurrentPeriodEnd() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.SavingsInterestPostingCurrentPeriodEnd)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) RetrieveFinancialYearBeginningMonth() int {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.FinancialYearBeginningMonth)
	if property.IsEnabled() {
		return int(derefInt64(property.Value))
	}
	return 1
}

func (s *ConfigurationDomainServiceJpa) RetrieveMinAllowedClientsInGroup() int {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.MinClientsInGroup)
	if property.IsEnabled() {
		return int(derefInt64(property.Value))
	}
	return 0
}

func (s *ConfigurationDomainServiceJpa) RetrieveMaxAllowedClientsInGroup() int {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.MaxClientsInGroup)
	if property.IsEnabled() {
		return int(derefInt64(property.Value))
	}
	return 0
}

func (s *ConfigurationDomainServiceJpa) IsMeetingMandatoryForJLGLoans() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.MeetingsMandatoryForJLGLoans)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) GetRoundingMode() int {
	const defaultValue = 6 // 6 stands for HALF-EVEN
	property := s.getGlobalConfigurationPropertyData(configurationconstants.RoundingMode)
	if property.IsEnabled() {
		value := int(derefInt64(property.Value))
		if value < 0 || value > 6 {
			return defaultValue
		}
		return value
	}
	return defaultValue
}

func (s *ConfigurationDomainServiceJpa) IsBackdatePenaltiesEnabled() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.BackdatePenaltiesEnabled)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsOrganisationStartDateEnabled() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.OrganisationStartDate)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) RetrieveOrganisationStartDate() *time.Time {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.OrganisationStartDate)
	return property.DateValue
}

func (s *ConfigurationDomainServiceJpa) IsPaymentTypeApplicableForDisbursementCharge() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.PaymentTypeApplicableForDisbursementCharges)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsSkippingMeetingOnFirstDayOfMonthEnabled() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.SkipRepaymentOnFirstDayOfMonth).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsFirstRepaymentDateAfterRescheduleAllowedOnHoliday() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.LoanRescheduleIsFirstPaydayAllowedOnHoliday).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsInterestToBeRecoveredFirstWhenGreaterThanEMI() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.IsInterestToBeRecoveredFirstWhenGreaterThanEMI).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsPrincipalCompoundingDisabledForOverdueLoans() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.IsPrincipalCompoundingDisabledForOverdueLoans).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) RetrievePeriodInNumberOfDaysForSkipMeetingDate() int64 {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.SkipRepaymentOnFirstDayOfMonth)
	return derefInt64(property.Value)
}

func (s *ConfigurationDomainServiceJpa) IsInterestChargedFromDateSameAsDisbursementDate() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.InterestChargedFromDateSameAsDisbursalDate)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsChangeEmiIfRepaymentDateSameAsDisbursementDateEnabled() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.ChangeEMIIfRepaymentDateSameAsDisbursementDate)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsDailyTPTLimitEnabled() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.DailyTPTLimit)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) GetDailyTPTLimit() int64 {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.DailyTPTLimit)
	return derefInt64(property.Value)
}

func (s *ConfigurationDomainServiceJpa) RemoveGlobalConfigurationPropertyDataFromCache() error {
	return s.globalConfigurationRepository.RemoveFromCache()
}

func (s *ConfigurationDomainServiceJpa) IsSMSOTPDeliveryEnabled() bool {
	property := s.getGlobalConfigurationPropertyData("use-sms-for-2fa")
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsEmailOTPDeliveryEnabled() bool {
	property := s.getGlobalConfigurationPropertyData("use-email-for-2fa")
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) RetrieveOTPCharacterLength() int {
	property := s.getGlobalConfigurationPropertyData("otp-character-length")
	const defaultValue = 6
	value := int(derefInt64(property.Value))
	if value < 1 {
		return defaultValue
	}
	return value
}

func (s *ConfigurationDomainServiceJpa) RetrieveOTPLiveTime() int {
	property := s.getGlobalConfigurationPropertyData("otp-validity-period")
	const defaultValue = 300
	value := int(derefInt64(property.Value))
	if value < 1 {
		return defaultValue
	}
	return value
}

func (s *ConfigurationDomainServiceJpa) RetrievePivotDateConfig() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.AllowBackdatedTransactionBeforeInterestPosting)
	return !property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsRelaxingDaysConfigForPivotDateEnabled() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.AllowBackdatedTransactionBeforeInterestPostingDateForDays)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) RetrieveRelaxingDaysConfigForPivotDate() int64 {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.AllowBackdatedTransactionBeforeInterestPostingDateForDays)
	if property.Value == nil {
		return 0
	}
	return *property.Value
}

func (s *ConfigurationDomainServiceJpa) IsSubRatesEnabled() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.SubRates).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) GetAccountMappingForPaymentType() string {
	allowedValues := AccountMappingForPaymentTypeAllowedValues
	property := s.getGlobalConfigurationPropertyData(allowedValues.ConfigName())
	if property.IsEnabled() {
		v, _ := allowedValues.ResolveValue(&property.StringValue)
		return v
	}
	return allowedValues.DefaultValue()
}

func (s *ConfigurationDomainServiceJpa) GetAccountMappingForCharge() string {
	allowedValues := AccountMappingForChargeAllowedValues
	property := s.getGlobalConfigurationPropertyData(allowedValues.ConfigName())
	if property.IsEnabled() {
		v, _ := allowedValues.ResolveValue(&property.StringValue)
		return v
	}
	return allowedValues.DefaultValue()
}

func (s *ConfigurationDomainServiceJpa) IsNextDayFixedDepositInterestTransferEnabledForPeriodEnd() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.FixedDepositTransferInterestNextDayForPeriodEndPosting)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsBusinessDateEnabled() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.EnableBusinessDate).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsCOBDateAdjustmentEnabled() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.EnableAutomaticCOBDateAdjustment).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsReversalTransactionAllowed() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.EnablePostReversalTxnsForReverseTransactions)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) RetrieveExternalEventsPurgeDaysCriteria() int64 {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.PurgeExternalEventsOlderThanDays)
	return derefInt64(property.Value)
}

func (s *ConfigurationDomainServiceJpa) RetrieveProcessedCommandsPurgeDaysCriteria() int64 {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.PurgeProcessedCommandsOlderThanDays)
	return derefInt64(property.Value)
}

func (s *ConfigurationDomainServiceJpa) RetrieveRepaymentDueDays() int64 {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.DaysBeforeRepaymentIsDue)
	return derefInt64(property.Value)
}

func (s *ConfigurationDomainServiceJpa) RetrieveRepaymentOverdueDays() int64 {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.DaysAfterRepaymentIsOverdue)
	return derefInt64(property.Value)
}

func (s *ConfigurationDomainServiceJpa) IsExternalIDAutoGenerationEnabled() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.EnableAutoGeneratedExternalID)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsAddressEnabled() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.EnableAddress)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsCOBBulkEventEnabled() bool {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.EnableCOBBulkEvent)
	return property.IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) RetrieveExternalEventBatchSize() int64 {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.ExternalEventBatchSize)
	return derefInt64(property.Value)
}

func (s *ConfigurationDomainServiceJpa) RetrieveReportExportS3FolderName() string {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.ReportExportS3FolderName)
	return property.StringValue
}

func (s *ConfigurationDomainServiceJpa) GetAccrualDateConfigForCharge() *ChargeAccrualDateConfig {
	return resolveChargeAccrualDate(ChargeAccrualDateAllowedValues)
}

func (s *ConfigurationDomainServiceJpa) GetWclChargeAccrualTime() *ChargeAccrualTimeConfig {
	return resolveChargeAccrualTime(WclChargeAccrualTimeAllowedValues)
}

func (s *ConfigurationDomainServiceJpa) GetNextPaymentDateConfigForLoan() *NextPaymentDueDateConfig {
	return resolveNextPaymentDueDate(NextPaymentDueDateAllowedValues)
}

func (s *ConfigurationDomainServiceJpa) IsImmediateChargeAccrualPostMaturityEnabled() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.EnableImmediateChargeAccrualPostMaturity).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsPlChargeAccrualRealTime() bool {
	return resolveChargeAccrualTime(PlChargeAccrualTimeAllowedValues) == &ChargeAccrualTimeConfigRealTime
}

func (s *ConfigurationDomainServiceJpa) GetAssetOwnerTransferOutstandingInterestStrategy() *OutstandingInterestStrategyConfig {
	return resolveOutstandingInterestStrategy(OutstandingInterestStrategyAllowedValues)
}

func (s *ConfigurationDomainServiceJpa) IsForceWithdrawalOnSavingsAccountEnabled() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.ForceWithdrawalOnSavingsAccount).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) GetForceWithdrawalOnSavingsAccountLimit() int64 {
	return derefInt64(s.getGlobalConfigurationPropertyData(configurationconstants.ForceWithdrawalOnSavingsAccount).Value)
}

func (s *ConfigurationDomainServiceJpa) GetPasswordReuseRestrictionCount() int {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.PasswordReuseCheckHistoryCount)
	if !property.IsEnabled() {
		return 0
	}
	if property.Value != nil && *property.Value > 0 {
		return int(*property.Value)
	}
	return 0
}

func (s *ConfigurationDomainServiceJpa) IsForcePasswordResetOnFirstLoginEnabled() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.ForcePasswordResetOnFirstLogin).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsMaxLoginRetriesEnabled() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.MaxLoginRetryAttempts).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) RetrieveMaxLoginRetries() int {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.MaxLoginRetryAttempts)
	if property.Value == nil {
		return 0
	}
	return int(*property.Value)
}

func (s *ConfigurationDomainServiceJpa) IsAllowCashAndNonCashAccrual() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.AllowCashAndNonCashAccrual).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsLoanLossProvisioningJobAutoPostEnabled() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.LoanLossProvisioningJobAutoPost).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) IsBlockTransactionsOnClosedOverpaidLoansEnabled() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.BlockTransactionsOnClosedOverpaidLoans).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) GetIncomeExpenseGLAccounts() string {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.IncomeExpenseGLAccounts)
	return property.StringValue
}

func (s *ConfigurationDomainServiceJpa) GetRetainedEarningGLAccount() string {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.RetainedEarningGLAccount)
	return property.StringValue
}

func (s *ConfigurationDomainServiceJpa) GetLastDayOfFinancialYear() int64 {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.LastDayOfFinancialYear)
	return derefInt64(property.Value)
}

func (s *ConfigurationDomainServiceJpa) GetLastMonthOfFinancialYear() int64 {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.LastMonthOfFinancialYear)
	return derefInt64(property.Value)
}

func (s *ConfigurationDomainServiceJpa) GetRetainedEarningUsedByReportName() string {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.RetainedEarningUsedByReportName)
	return property.StringValue
}

func (s *ConfigurationDomainServiceJpa) GetRetainedEarningWorkingCapitalUsedByReportName() string {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.RetainedEarningWCUsedByReportName)
	return property.StringValue
}

func (s *ConfigurationDomainServiceJpa) IsBackdatedTransactionsDisallowed() bool {
	return s.getGlobalConfigurationPropertyData(configurationconstants.DisallowBackdatedTransactions).IsEnabled()
}

func (s *ConfigurationDomainServiceJpa) RetrieveBackdatedTransactionsToleranceDays() int64 {
	return derefInt64(s.getGlobalConfigurationPropertyData(configurationconstants.DisallowBackdatedTransactions).Value)
}

func (s *ConfigurationDomainServiceJpa) GetOfficeID() int64 {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.OfficeID)
	return derefInt64(property.Value)
}

func (s *ConfigurationDomainServiceJpa) RetrievePayoffSchedulePreviewMaxPayoffPeriods() int64 {
	return derefInt64(s.getGlobalConfigurationPropertyData(configurationconstants.PayoffSchedulePreviewMaxPayoffPeriods).Value)
}

func (s *ConfigurationDomainServiceJpa) RetrievePayoffSchedulePreviewMaxTermPeriods() int64 {
	return derefInt64(s.getGlobalConfigurationPropertyData(configurationconstants.PayoffSchedulePreviewMaxTermPeriods).Value)
}

func (s *ConfigurationDomainServiceJpa) GetIdempotencyRecoverableErrorCodes() map[string]struct{} {
	property := s.getGlobalConfigurationPropertyData(configurationconstants.IdempotencyRecoverableErrorCodes)
	if !property.IsEnabled() || strings.TrimSpace(property.StringValue) == "" {
		return map[string]struct{}{}
	}
	result := make(map[string]struct{})
	for _, code := range strings.Split(property.StringValue, ",") {
		trimmed := strings.TrimSpace(code)
		if trimmed != "" {
			result[trimmed] = struct{}{}
		}
	}
	return result
}

var cacheTypeValue int = 1

// helper functions

func (s *ConfigurationDomainServiceJpa) getGlobalConfigurationPropertyData(propertyName string) *configurationdata.GlobalConfigurationPropertyData {
	data, err := s.globalConfigurationRepository.FindOneByNameWithNotFoundDetection(propertyName)
	if err != nil {
		panic(err)
	}
	return data
}

func derefInt64(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}

func derefString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func (s *ConfigurationDomainServiceJpa) resolveAllLoanStatuses(allowedValues ...*AllowedValues) []loandomain.LoanStatus {
	return resolveAllLoanStatuses(allowedValues...)
}
