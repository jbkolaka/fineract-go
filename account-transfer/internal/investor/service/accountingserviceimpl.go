package service

import (
	journalentryservice "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/accounting/journalentry/service"
	"time"

	journalentrydomain "github.com/jbkolaka/fineract-go/accounting/internal/accounting/journalentry/domain"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio"
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
	"github.com/shopspring/decimal"
)

// AccountingServiceImpl implements AccountingService.
type AccountingServiceImpl struct {
	helper                                                   *journalentryservice.InvestorAccountingHelper
	externalAssetOwnerTransferJournalEntryMappingRepository  investordomain.ExternalAssetOwnerTransferJournalEntryMappingRepository
	externalAssetOwnerJournalEntryMappingRepository          investordomain.ExternalAssetOwnerJournalEntryMappingRepository
	financialActivityAccountRepository                       financialactivityaccountdomain.FinancialActivityAccountRepositoryWrapper
	externalAssetOwnerTransferOutstandingInterestCalculation investorservice.ExternalAssetOwnerTransferOutstandingInterestCalculation
}

func NewAccountingServiceImpl(
	helper *journalentryservice.InvestorAccountingHelper,
	externalAssetOwnerTransferJournalEntryMappingRepository investordomain.ExternalAssetOwnerTransferJournalEntryMappingRepository,
	externalAssetOwnerJournalEntryMappingRepository investordomain.ExternalAssetOwnerJournalEntryMappingRepository,
	financialActivityAccountRepository financialactivityaccountdomain.FinancialActivityAccountRepositoryWrapper,
	externalAssetOwnerTransferOutstandingInterestCalculation investorservice.ExternalAssetOwnerTransferOutstandingInterestCalculation,
) *AccountingServiceImpl {
	return &AccountingServiceImpl{
		helper: helper,
		externalAssetOwnerTransferJournalEntryMappingRepository:  externalAssetOwnerTransferJournalEntryMappingRepository,
		externalAssetOwnerJournalEntryMappingRepository:          externalAssetOwnerJournalEntryMappingRepository,
		financialActivityAccountRepository:                       financialActivityAccountRepository,
		externalAssetOwnerTransferOutstandingInterestCalculation: externalAssetOwnerTransferOutstandingInterestCalculation,
	}
}

var _ AccountingService = (*AccountingServiceImpl)(nil)

func (s *AccountingServiceImpl) CreateJournalEntriesForSaleAssetTransfer(loan *loandomain.Loan, transfer *investordomain.ExternalAssetOwnerTransfer, previousOwner *investordomain.ExternalAssetOwner) error {
	newOwner := transfer.Owner()
	journalEntryList, err := s.createJournalEntries(loan, transfer, true)
	if err != nil {
		return err
	}
	if err := s.createMappingToTransfer(transfer, journalEntryList); err != nil {
		return err
	}

	financialActivityAccount, err := s.financialActivityAccountRepository.FindByFinancialActivityTypeWithNotFoundDetection(accountingcommon.FinancialActivityAssetTransfer.Value())
	if err != nil {
		return err
	}
	for _, journalEntry := range journalEntryList {
		if s.isOwnedByFinancialActivityAccount(journalEntry, financialActivityAccount) {
			if err := s.CreateMappingToOwner(nil, journalEntry); err != nil {
				return err
			}
			continue
		}

		owner := s.determineOwnerForSale(journalEntry, loan, previousOwner, newOwner)
		if err := s.CreateMappingToOwner(owner, journalEntry); err != nil {
			return err
		}
	}
	return nil
}

func (s *AccountingServiceImpl) CreateJournalEntriesForBuybackAssetTransfer(loan *loandomain.Loan, transfer *investordomain.ExternalAssetOwnerTransfer) error {
	previousOwner := transfer.Owner()
	journalEntryList, err := s.createJournalEntries(loan, transfer, false)
	if err != nil {
		return err
	}
	if err := s.createMappingToTransfer(transfer, journalEntryList); err != nil {
		return err
	}

	financialActivityAccount, err := s.financialActivityAccountRepository.FindByFinancialActivityTypeWithNotFoundDetection(accountingcommon.FinancialActivityAssetTransfer.Value())
	if err != nil {
		return err
	}
	for _, journalEntry := range journalEntryList {
		if s.isOwnedByFinancialActivityAccount(journalEntry, financialActivityAccount) {
			if err := s.CreateMappingToOwner(nil, journalEntry); err != nil {
				return err
			}
			continue
		}

		owner := s.determineOwnerForBuyback(journalEntry, loan, previousOwner)
		if err := s.CreateMappingToOwner(owner, journalEntry); err != nil {
			return err
		}
	}
	return nil
}

func (s *AccountingServiceImpl) createJournalEntries(loan *loandomain.Loan, transfer *investordomain.ExternalAssetOwnerTransfer, isReversalOrder bool) ([]*journalentrydomain.JournalEntry, error) {
	if err := s.helper.CheckForBranchClosures(loan.Office().ID(), transfer.SettlementDate()); err != nil {
		return nil, err
	}
	// transaction properties
	transactionID := transfer.ID()
	transactionDate := transfer.SettlementDate()
	principalAmount := loan.Summary().TotalPrincipalOutstanding()
	// We have different strategies to calculate outstanding interest
	interestAmount, err := s.externalAssetOwnerTransferOutstandingInterestCalculation.CalculateOutstandingInterest(loan)
	if err != nil {
		return nil, err
	}
	feesAmount := loan.Summary().TotalFeeChargesOutstanding()
	penaltiesAmount := loan.Summary().TotalPenaltyChargesOutstanding()
	overPaymentAmount := loan.TotalOverpaid()

	// Moving money to asset transfer account
	journalEntryList, err := s.createJournalEntriesForAmounts(loan, transactionID, transactionDate, principalAmount,
		interestAmount, feesAmount, penaltiesAmount, overPaymentAmount, !isReversalOrder)
	if err != nil {
		return nil, err
	}
	// Moving money from asset transfer account
	moreEntries, err := s.createJournalEntriesForAmounts(loan, transactionID, transactionDate, principalAmount, interestAmount, feesAmount,
		penaltiesAmount, overPaymentAmount, isReversalOrder)
	if err != nil {
		return nil, err
	}
	journalEntryList = append(journalEntryList, moreEntries...)
	return journalEntryList, nil
}

func (s *AccountingServiceImpl) CreateMappingToOwner(owner *investordomain.ExternalAssetOwner, journalEntry *journalentrydomain.JournalEntry) error {
	if owner == nil {
		return nil
	}

	mapping := &investordomain.ExternalAssetOwnerJournalEntryMapping{}
	mapping.SetJournalEntry(journalEntry)
	mapping.SetOwner(owner)
	_, err := s.externalAssetOwnerJournalEntryMappingRepository.SaveAndFlush(mapping)
	return err
}

func (s *AccountingServiceImpl) determineOwnerForSale(journalEntry *journalentrydomain.JournalEntry, loan *loandomain.Loan, previousOwner, newOwner *investordomain.ExternalAssetOwner) *investordomain.ExternalAssetOwner {
	isOverpaid := loandomain.LoanStatusOverpaid == loan.Status()

	if isOverpaid {
		if journalEntry.IsCreditEntry() {
			return newOwner
		}
		if journalEntry.IsDebitEntry() {
			return previousOwner
		}
	} else {
		if journalEntry.IsCreditEntry() {
			return previousOwner
		}
		if journalEntry.IsDebitEntry() {
			return newOwner
		}
	}

	panic("Given journalEntry has invalid type: " + journalEntry.Type())
}

func (s *AccountingServiceImpl) determineOwnerForBuyback(journalEntry *journalentrydomain.JournalEntry, loan *loandomain.Loan, previousOwner *investordomain.ExternalAssetOwner) *investordomain.ExternalAssetOwner {
	isOverpaid := loandomain.LoanStatusOverpaid == loan.Status()
	if isOverpaid && journalEntry.IsDebitEntry() {
		return previousOwner
	}

	if !isOverpaid && journalEntry.IsCreditEntry() {
		return previousOwner
	}

	return nil
}

func (s *AccountingServiceImpl) createMappingToTransfer(transfer *investordomain.ExternalAssetOwnerTransfer, journalEntryList []*journalentrydomain.JournalEntry) error {
	for _, journalEntry := range journalEntryList {
		mapping := &investordomain.ExternalAssetOwnerTransferJournalEntryMapping{}
		mapping.SetJournalEntry(journalEntry)
		mapping.SetOwnerTransfer(transfer)
		if _, err := s.externalAssetOwnerTransferJournalEntryMappingRepository.SaveAndFlush(mapping); err != nil {
			return err
		}
	}
	return nil
}

func (s *AccountingServiceImpl) createJournalEntriesForAmounts(loan *loandomain.Loan, transactionID int64, transactionDate time.Time,
	principalAmount, interestAmount, feesAmount, penaltiesAmount, overPaymentAmount decimal.Decimal, isReversalOrder bool,
) ([]*journalentrydomain.JournalEntry, error) {
	loanProductID := loan.ProductID()
	loanID := loan.ID()
	office := loan.Office()
	currencyCode := loan.CurrencyCode()
	var journalEntryList []*journalentrydomain.JournalEntry
	totalDebitAmount := decimal.Zero
	accountMap := make(map[*glaccountdomain.GLAccount]decimal.Decimal)

	// principal entry
	if mathutil.IsGreaterThanZero(principalAmount) {
		totalDebitAmount = totalDebitAmount.Add(principalAmount)
		var account *glaccountdomain.GLAccount
		if loan.IsChargedOff() {
			chargeOffReasonID := loan.FetchChargeOffReasonID()
			var mapping *producttoaccountmappingdomain.ProductToGLAccountMapping
			if chargeOffReasonID != nil {
				var err error
				mapping, err = s.helper.GetChargeOffMappingByCodeValue(loanProductID, portfolio.PortfolioProductTypeLoan, *chargeOffReasonID)
				if err != nil {
					return nil, err
				}
			}
			if mapping != nil {
				account = mapping.GLAccount()
			} else {
				accrualAccount := accountingcommon.AccrualAccountsForLoanChargeOffExpense
				if loan.IsFraud() {
					accrualAccount = accountingcommon.AccrualAccountsForLoanChargeOffFraudExpense
				}
				var err error
				account, err = s.helper.GetLinkedGLAccountForLoanProduct(loanProductID, accrualAccount.Value())
				if err != nil {
					return nil, err
				}
			}
		} else {
			var err error
			account, err = s.helper.GetLinkedGLAccountForLoanProduct(loanProductID, accountingcommon.AccrualAccountsForLoanLoanPortfolio.Value())
			if err != nil {
				return nil, err
			}
		}
		accountMap[account] = principalAmount
	}

	// interest entry
	if mathutil.IsGreaterThanZero(interestAmount) {
		accrualAccount := accountingcommon.AccrualAccountsForLoanInterestReceivable
		if loan.IsChargedOff() {
			accrualAccount = accountingcommon.AccrualAccountsForLoanIncomeFromChargeOffInterest
		}
		totalDebitAmount = totalDebitAmount.Add(interestAmount)
		account, err := s.helper.GetLinkedGLAccountForLoanProduct(loanProductID, accrualAccount.Value())
		if err != nil {
			return nil, err
		}
		if amount, exists := accountMap[account]; exists {
			accountMap[account] = amount.Add(interestAmount)
		} else {
			accountMap[account] = interestAmount
		}
	}

	// fee entry
	if mathutil.IsGreaterThanZero(feesAmount) {
		accrualAccount := accountingcommon.AccrualAccountsForLoanFeesReceivable
		if loan.IsChargedOff() {
			accrualAccount = accountingcommon.AccrualAccountsForLoanIncomeFromChargeOffFees
		}
		totalDebitAmount = totalDebitAmount.Add(feesAmount)
		account, err := s.helper.GetLinkedGLAccountForLoanProduct(loanProductID, accrualAccount.Value())
		if err != nil {
			return nil, err
		}
		if amount, exists := accountMap[account]; exists {
			accountMap[account] = amount.Add(feesAmount)
		} else {
			accountMap[account] = feesAmount
		}
	}

	// penalty entry
	if mathutil.IsGreaterThanZero(penaltiesAmount) {
		accrualAccount := accountingcommon.AccrualAccountsForLoanPenaltiesReceivable
		if loan.IsChargedOff() {
			accrualAccount = accountingcommon.AccrualAccountsForLoanIncomeFromChargeOffPenalty
		}
		totalDebitAmount = totalDebitAmount.Add(penaltiesAmount)
		account, err := s.helper.GetLinkedGLAccountForLoanProduct(loanProductID, accrualAccount.Value())
		if err != nil {
			return nil, err
		}
		if amount, exists := accountMap[account]; exists {
			accountMap[account] = amount.Add(penaltiesAmount)
		} else {
			accountMap[account] = penaltiesAmount
		}
	}

	// overpaid entry
	if mathutil.IsGreaterThanZero(overPaymentAmount) {
		totalDebitAmount = totalDebitAmount.Add(overPaymentAmount)
		account, err := s.helper.GetLinkedGLAccountForLoanProduct(loanProductID, accountingcommon.AccrualAccountsForLoanOverpayment.Value())
		if err != nil {
			return nil, err
		}
		if amount, exists := accountMap[account]; exists {
			accountMap[account] = amount.Add(overPaymentAmount)
		} else {
			accountMap[account] = overPaymentAmount
		}
	}

	// asset transfer entry
	for account, amount := range accountMap {
		entry, err := s.helper.CreateCreditJournalEntryOrReversalForInvestor(office, currencyCode, loanID, transactionID,
			transactionDate, amount, isReversalOrder, account)
		if err != nil {
			return nil, err
		}
		journalEntryList = append(journalEntryList, entry)
	}
	if mathutil.IsGreaterThanZero(totalDebitAmount) {
		entry, err := s.helper.CreateDebitJournalEntryOrReversalForInvestor(office, currencyCode,
			accountingcommon.FinancialActivityAssetTransfer.Value(), loanProductID, loanID, transactionID, transactionDate,
			totalDebitAmount, isReversalOrder)
		if err != nil {
			return nil, err
		}
		journalEntryList = append(journalEntryList, entry)
	}
	return journalEntryList, nil
}

func (s *AccountingServiceImpl) isOwnedByFinancialActivityAccount(journalEntry *journalentrydomain.JournalEntry, financialActivityAccount *financialactivityaccountdomain.FinancialActivityAccount) bool {
	return financialActivityAccount.GLAccount().ID() == journalEntry.GLAccount().ID()
}
