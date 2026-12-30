package domain

import (
	"time"

	cachedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/cache/domain"
	loandomain "github.com/jbkolaka/fineract-go/fineract-common/internal/portfolio/loanaccount/domain"
)

// ConfigurationDomainService provides read/write access to global configuration.
type ConfigurationDomainService interface {
	IsMakerCheckerEnabledForTask(taskPermissionCode string) bool
	GetAllowedLoanStatusesForExternalAssetTransfer() []loandomain.LoanStatus
	GetAllowedLoanStatusesOfDelayedSettlementForExternalAssetTransfer() []loandomain.LoanStatus
	IsSameMakerCheckerEnabled() bool
	IsAmazonS3Enabled() bool
	IsRescheduleFutureRepaymentsEnabled() bool
	IsRescheduleRepaymentsOnHolidaysEnabled() bool
	AllowTransactionsOnHolidayEnabled() bool
	AllowTransactionsOnNonWorkingDayEnabled() bool
	IsConstraintApproachEnabledForDatatables() bool
	IsEhcacheEnabled() bool
	UpdateCache(cacheType cachedomain.CacheType) error
	RetrievePenaltyWaitPeriod() int64
	IsPasswordForcedResetEnable() bool
	RetrievePasswordLiveTime() int64
	RetrieveGraceOnPenaltyPostingPeriod() int64
	RetrieveOpeningBalancesContraAccount() int64
	IsSavingsInterestPostingAtCurrentPeriodEnd() bool
	RetrieveFinancialYearBeginningMonth() int
	RetrieveMinAllowedClientsInGroup() int
	RetrieveMaxAllowedClientsInGroup() int
	IsMeetingMandatoryForJLGLoans() bool
	GetRoundingMode() int
	IsBackdatePenaltiesEnabled() bool
	IsOrganisationStartDateEnabled() bool
	RetrieveOrganisationStartDate() *time.Time
	IsPaymentTypeApplicableForDisbursementCharge() bool
	IsInterestChargedFromDateSameAsDisbursementDate() bool
	IsSkippingMeetingOnFirstDayOfMonthEnabled() bool
	IsInterestToBeRecoveredFirstWhenGreaterThanEMI() bool
	IsPrincipalCompoundingDisabledForOverdueLoans() bool
	RetrievePeriodInNumberOfDaysForSkipMeetingDate() int64
	IsChangeEmiIfRepaymentDateSameAsDisbursementDateEnabled() bool
	IsDailyTPTLimitEnabled() bool
	GetDailyTPTLimit() int64
	RemoveGlobalConfigurationPropertyDataFromCache() error
	IsSMSOTPDeliveryEnabled() bool
	IsEmailOTPDeliveryEnabled() bool
	RetrieveOTPCharacterLength() int
	RetrieveOTPLiveTime() int
	IsSubRatesEnabled() bool
	IsFirstRepaymentDateAfterRescheduleAllowedOnHoliday() bool
	GetAccountMappingForPaymentType() string
	GetAccountMappingForCharge() string
	IsNextDayFixedDepositInterestTransferEnabledForPeriodEnd() bool
	RetrievePivotDateConfig() bool
	IsRelaxingDaysConfigForPivotDateEnabled() bool
	RetrieveRelaxingDaysConfigForPivotDate() int64
	IsBusinessDateEnabled() bool
	IsCOBDateAdjustmentEnabled() bool
	IsReversalTransactionAllowed() bool
	RetrieveExternalEventsPurgeDaysCriteria() int64
	RetrieveProcessedCommandsPurgeDaysCriteria() int64
	RetrieveRepaymentDueDays() int64
	RetrieveRepaymentOverdueDays() int64
	IsExternalIDAutoGenerationEnabled() bool
	IsAddressEnabled() bool
	IsCOBBulkEventEnabled() bool
	RetrieveExternalEventBatchSize() int64
	RetrieveReportExportS3FolderName() string
	GetAccrualDateConfigForCharge() *ChargeAccrualDateConfig
	GetWclChargeAccrualTime() *ChargeAccrualTimeConfig
	GetNextPaymentDateConfigForLoan() *NextPaymentDueDateConfig
	IsImmediateChargeAccrualPostMaturityEnabled() bool
	IsPlChargeAccrualRealTime() bool
	GetAssetOwnerTransferOutstandingInterestStrategy() *OutstandingInterestStrategyConfig
	IsForceWithdrawalOnSavingsAccountEnabled() bool
	GetForceWithdrawalOnSavingsAccountLimit() int64
	GetPasswordReuseRestrictionCount() int
	IsForcePasswordResetOnFirstLoginEnabled() bool
	IsMaxLoginRetriesEnabled() bool
	RetrieveMaxLoginRetries() int
	GetIncomeExpenseGLAccounts() string
	GetRetainedEarningGLAccount() string
	GetLastDayOfFinancialYear() int64
	GetLastMonthOfFinancialYear() int64
	GetRetainedEarningUsedByReportName() string
	GetRetainedEarningWorkingCapitalUsedByReportName() string
	GetOfficeID() int64
	IsAllowCashAndNonCashAccrual() bool
	IsBlockTransactionsOnClosedOverpaidLoansEnabled() bool
	IsBackdatedTransactionsDisallowed() bool
	RetrieveBackdatedTransactionsToleranceDays() int64
	RetrievePayoffSchedulePreviewMaxPayoffPeriods() int64
	RetrievePayoffSchedulePreviewMaxTermPeriods() int64
	IsLoanLossProvisioningJobAutoPostEnabled() bool
	GetIdempotencyRecoverableErrorCodes() map[string]struct{}
}
