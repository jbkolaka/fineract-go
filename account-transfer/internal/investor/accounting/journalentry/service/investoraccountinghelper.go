package journalentryservice

import (
	"time"

	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/closure/domain"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/common"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/financialactivityaccount/domain"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/glaccount/domain"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/journalentry/domain"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/journalentry/exception"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/producttoaccountmapping/domain"
	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/producttoaccountmapping/exception"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/organisation/office/domain"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio"
)

const InvestorTransferIdentifier = "I"

// InvestorAccountingHelper provides accounting helpers for investor transfers.
type InvestorAccountingHelper struct {
	glJournalEntryRepository           journalentrydomain.JournalEntryRepository
	accountMappingRepository           producttoaccountmappingdomain.ProductToGLAccountMappingRepository
	financialActivityAccountRepository financialactivityaccountdomain.FinancialActivityAccountRepositoryWrapper
	closureRepository                  closuredomain.GLClosureRepository
}

func NewInvestorAccountingHelper(
	glJournalEntryRepository journalentrydomain.JournalEntryRepository,
	accountMappingRepository producttoaccountmappingdomain.ProductToGLAccountMappingRepository,
	financialActivityAccountRepository financialactivityaccountdomain.FinancialActivityAccountRepositoryWrapper,
	closureRepository closuredomain.GLClosureRepository,
) *InvestorAccountingHelper {
	return &InvestorAccountingHelper{
		glJournalEntryRepository:           glJournalEntryRepository,
		accountMappingRepository:           accountMappingRepository,
		financialActivityAccountRepository: financialActivityAccountRepository,
		closureRepository:                  closureRepository,
	}
}

func (h *InvestorAccountingHelper) CheckForBranchClosures(officeID int64, transactionDate time.Time) error {
	// check if an accounting closure has happened for this branch after the transaction Date
	gLClosure, err := h.getLatestClosureByBranch(officeID)
	if err != nil {
		return err
	}
	if gLClosure != nil && !service.IsAfter(transactionDate, gLClosure.ClosingDate()) {
		return journalentryexception.NewJournalEntryInvalidException(
			journalentryexception.GlJournalEntryInvalidReasonAccountingClosed,
			gLClosure.ClosingDate(), nil, nil)
	}
	return nil
}

func (h *InvestorAccountingHelper) CreateDebitJournalEntryOrReversalForInvestor(
	office *officedomain.Office, currencyCode string, accountMappingTypeID int,
	loanProductID, loanID, transactionID int64, transactionDate time.Time,
	amount decimal.Decimal, isReversalOrder bool,
) (*journalentrydomain.JournalEntry, error) {
	account, err := h.GetLinkedGLAccountForLoanProduct(loanProductID, accountMappingTypeID)
	if err != nil {
		return nil, err
	}
	if isReversalOrder {
		return h.createCreditJournalEntryForInvestor(office, currencyCode, account, loanID, transactionID, transactionDate, amount)
	}
	return h.createDebitJournalEntryForInvestor(office, currencyCode, account, loanID, transactionID, transactionDate, amount)
}

func (h *InvestorAccountingHelper) CreateCreditJournalEntryOrReversalForInvestor(
	office *officedomain.Office, currencyCode string, loanID, transactionID int64,
	transactionDate time.Time, amount decimal.Decimal, isReversalOrder bool,
	account *glaccountdomain.GLAccount,
) (*journalentrydomain.JournalEntry, error) {
	if isReversalOrder {
		return h.createDebitJournalEntryForInvestor(office, currencyCode, account, loanID, transactionID, transactionDate, amount)
	}
	return h.createCreditJournalEntryForInvestor(office, currencyCode, account, loanID, transactionID, transactionDate, amount)
}

func (h *InvestorAccountingHelper) GetChargeOffMappingByCodeValue(
	loanProductID int64, productType portfolio.PortfolioProductType, chargeOffReasonID int64,
) (*producttoaccountmappingdomain.ProductToGLAccountMapping, error) {
	return h.accountMappingRepository.FindChargeOffReasonMapping(loanProductID, productType.Value(), chargeOffReasonID)
}

func (h *InvestorAccountingHelper) createCreditJournalEntryForInvestor(
	office *officedomain.Office, currencyCode string, account *glaccountdomain.GLAccount,
	loanID, transactionID int64, transactionDate time.Time, amount decimal.Decimal,
) (*journalentrydomain.JournalEntry, error) {
	manualEntry := false
	modifiedTransactionID := InvestorTransferIdentifier + strconv.FormatInt(transactionID, 10)
	journalEntry := journalentrydomain.JournalEntryCreateNew(
		office, nil, account, currencyCode, modifiedTransactionID, manualEntry,
		transactionDate, journalentrydomain.JournalEntryTypeCredit, amount, nil,
		portfolio.PortfolioProductTypeLoan.Value(), loanID, nil, nil, nil, nil, nil)
	return h.glJournalEntryRepository.SaveAndFlush(journalEntry)
}

func (h *InvestorAccountingHelper) createDebitJournalEntryForInvestor(
	office *officedomain.Office, currencyCode string, account *glaccountdomain.GLAccount,
	loanID, transactionID int64, transactionDate time.Time, amount decimal.Decimal,
) (*journalentrydomain.JournalEntry, error) {
	manualEntry := false
	modifiedTransactionID := InvestorTransferIdentifier + strconv.FormatInt(transactionID, 10)
	journalEntry := journalentrydomain.JournalEntryCreateNew(
		office, nil, account, currencyCode, modifiedTransactionID, manualEntry,
		transactionDate, journalentrydomain.JournalEntryTypeDebit, amount, nil,
		portfolio.PortfolioProductTypeLoan.Value(), loanID, nil, nil, nil, nil, nil)
	return h.glJournalEntryRepository.SaveAndFlush(journalEntry)
}

func (h *InvestorAccountingHelper) GetLinkedGLAccountForLoanProduct(
	loanProductID int64, accountMappingTypeID int,
) (*glaccountdomain.GLAccount, error) {
	if h.isOrganizationAccount(accountMappingTypeID) {
		financialActivityAccount, err := h.financialActivityAccountRepository.FindByFinancialActivityTypeWithNotFoundDetection(accountMappingTypeID)
		if err != nil {
			return nil, err
		}
		return financialActivityAccount.GLAccount(), nil
	}

	accountMapping, err := h.accountMappingRepository.FindCoreProductToFinAccountMapping(
		loanProductID, portfolio.PortfolioProductTypeLoan.Value(), accountMappingTypeID)
	if err != nil {
		return nil, err
	}
	if accountMapping == nil {
		return nil, producttoaccountmappingexception.NewProductToGLAccountMappingNotFoundException(
			portfolio.PortfolioProductTypeLoan, loanProductID,
			common.AccrualAccountsForLoanFromInt(accountMappingTypeID).String())
	}
	return accountMapping.GLAccount(), nil
}

func (h *InvestorAccountingHelper) isOrganizationAccount(accountMappingTypeID int) bool {
	return common.FinancialActivityFromInt(accountMappingTypeID) != nil
}

func (h *InvestorAccountingHelper) getLatestClosureByBranch(officeID int64) (*closuredomain.GLClosure, error) {
	return h.closureRepository.GetLatestGLClosureByBranch(officeID)
}
