package service

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/organisation/monetary/mapper"
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
	loanservice "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/service"
	"github.com/shopspring/decimal"
)

// ExternalAssetOwnerTransferOutstandingInterestCalculation calculates the
// outstanding interest for a loan being transferred to an external asset owner.
type ExternalAssetOwnerTransferOutstandingInterestCalculation struct {
	loanSummaryDataProvider    loanservice.LoanSummaryProviderDelegate
	configurationDomainService configurationdomain.ConfigurationDomainService
	loanReadPlatformService    loanservice.LoanReadPlatformService
	currencyMapper             mapper.CurrencyMapper
}

func NewExternalAssetOwnerTransferOutstandingInterestCalculation(
	loanSummaryDataProvider loanservice.LoanSummaryProviderDelegate,
	configurationDomainService configurationdomain.ConfigurationDomainService,
	loanReadPlatformService loanservice.LoanReadPlatformService,
	currencyMapper mapper.CurrencyMapper,
) *ExternalAssetOwnerTransferOutstandingInterestCalculation {
	return &ExternalAssetOwnerTransferOutstandingInterestCalculation{
		loanSummaryDataProvider:    loanSummaryDataProvider,
		configurationDomainService: configurationDomainService,
		loanReadPlatformService:    loanReadPlatformService,
		currencyMapper:             currencyMapper,
	}
}

func (c *ExternalAssetOwnerTransferOutstandingInterestCalculation) fetchLoanSummaryDataProvider(loan *loandomain.Loan) loanservice.LoanSummaryDataProvider {
	return c.loanSummaryDataProvider.ResolveLoanSummaryDataProvider(loan.TransactionProcessingStrategyCode())
}

func (c *ExternalAssetOwnerTransferOutstandingInterestCalculation) CalculateOutstandingInterest(loan *loandomain.Loan) (decimal.Decimal, error) {
	// If loan is not active, there should be no outstanding interest
	if !loan.IsOpen() {
		return decimal.Zero, nil
	}

	switch c.configurationDomainService.GetAssetOwnerTransferOutstandingInterestStrategy() {
	case configurationdomain.AssetOwnerTransferOutstandingInterestStrategyTotalOutstandingInterest:
		return loan.Summary().TotalInterestOutstanding(), nil
	case configurationdomain.AssetOwnerTransferOutstandingInterestStrategyPayableOutstandingInterest:
		loanAccountData, err := c.loanReadPlatformService.RetrieveOne(loan.ID())
		if err != nil {
			return decimal.Zero, err
		}
		loanAccountData, err = c.loanReadPlatformService.FetchRepaymentScheduleData(loanAccountData)
		if err != nil {
			return decimal.Zero, err
		}
		businessDate := service.GetBusinessLocalDate()
		var duePayableAmount monetarydomain.Money
		for _, installment := range loan.RepaymentScheduleInstallments(func(i *loandomain.RepaymentScheduleInstallment) bool {
			return !i.DueDate().After(businessDate)
		}) {
			interest := installment.InterestOutstanding(loan.Currency())
			if duePayableAmount.IsZero() {
				duePayableAmount = interest
			} else {
				duePayableAmount = duePayableAmount.Plus(interest)
			}
		}
		notDuePayableAmount, err := c.fetchLoanSummaryDataProvider(loan).ComputeTotalUnpaidPayableNotDueInterestAmountOnActualPeriod(
			loan, loanAccountData.RepaymentSchedule().Periods(), businessDate,
			c.currencyMapper.Map(loan.Currency()), duePayableAmount.Amount())
		if err != nil {
			return decimal.Zero, err
		}
		return duePayableAmount.Amount().Add(notDuePayableAmount), nil
	}
	return decimal.Zero, nil
}
