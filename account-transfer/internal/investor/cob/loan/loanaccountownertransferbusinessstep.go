package loan

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jbkolaka/fineract-go/loan/internal/cob/loan"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/infrastructure/event/business/domain/loan"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/infrastructure/event/business/service"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/service"
	"github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
	"github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/service"
	"github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanproduct/domain"
	"github.com/shopspring/decimal"
)

// FutureDate99991231 is the sentinel "infinite" effective-date end.
var FutureDate99991231 = time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)

var pendingStatuses = []investordata.ExternalTransferStatus{
	investordata.ExternalTransferStatusPendingIntermediate,
	investordata.ExternalTransferStatusPending,
}

var buybackStatuses = []investordata.ExternalTransferStatus{
	investordata.ExternalTransferStatusBuybackIntermediate,
	investordata.ExternalTransferStatusBuyback,
}

// LoanAccountOwnerTransferBusinessStep executes the external asset owner
// transfer business step during COB.
type LoanAccountOwnerTransferBusinessStep struct {
	externalAssetOwnerTransferRepository                     investordomain.ExternalAssetOwnerTransferRepository
	externalAssetOwnerTransferLoanMappingRepository          investordomain.ExternalAssetOwnerTransferLoanMappingRepository
	loanJournalEntryPoster                                   loanservice.LoanJournalEntryPoster
	businessEventNotifierService                             eventservice.BusinessEventNotifierService
	loanTransferabilityService                               investorservice.LoanTransferabilityService
	delayedSettlementAttributeService                        investorservice.DelayedSettlementAttributeService
	externalAssetOwnerTransferOutstandingInterestCalculation investorservice.ExternalAssetOwnerTransferOutstandingInterestCalculation
	loanCapitalizedIncomeAmortizationProcessingService       loanservice.LoanCapitalizedIncomeAmortizationProcessingService
	loanBuyDownFeeAmortizationProcessingService              loanservice.LoanBuyDownFeeAmortizationProcessingService
	externalAssetOwnerLoanAttributesWriteService             investorservice.ExternalAssetOwnerLoanAttributesWriteService
}

func NewLoanAccountOwnerTransferBusinessStep(
	externalAssetOwnerTransferRepository investordomain.ExternalAssetOwnerTransferRepository,
	externalAssetOwnerTransferLoanMappingRepository investordomain.ExternalAssetOwnerTransferLoanMappingRepository,
	loanJournalEntryPoster loanservice.LoanJournalEntryPoster,
	businessEventNotifierService eventservice.BusinessEventNotifierService,
	loanTransferabilityService investorservice.LoanTransferabilityService,
	delayedSettlementAttributeService investorservice.DelayedSettlementAttributeService,
	externalAssetOwnerTransferOutstandingInterestCalculation investorservice.ExternalAssetOwnerTransferOutstandingInterestCalculation,
	loanCapitalizedIncomeAmortizationProcessingService loanservice.LoanCapitalizedIncomeAmortizationProcessingService,
	loanBuyDownFeeAmortizationProcessingService loanservice.LoanBuyDownFeeAmortizationProcessingService,
	externalAssetOwnerLoanAttributesWriteService investorservice.ExternalAssetOwnerLoanAttributesWriteService,
) *LoanAccountOwnerTransferBusinessStep {
	return &LoanAccountOwnerTransferBusinessStep{
		externalAssetOwnerTransferRepository:                     externalAssetOwnerTransferRepository,
		externalAssetOwnerTransferLoanMappingRepository:          externalAssetOwnerTransferLoanMappingRepository,
		loanJournalEntryPoster:                                   loanJournalEntryPoster,
		businessEventNotifierService:                             businessEventNotifierService,
		loanTransferabilityService:                               loanTransferabilityService,
		delayedSettlementAttributeService:                        delayedSettlementAttributeService,
		externalAssetOwnerTransferOutstandingInterestCalculation: externalAssetOwnerTransferOutstandingInterestCalculation,
		loanCapitalizedIncomeAmortizationProcessingService:       loanCapitalizedIncomeAmortizationProcessingService,
		loanBuyDownFeeAmortizationProcessingService:              loanBuyDownFeeAmortizationProcessingService,
		externalAssetOwnerLoanAttributesWriteService:             externalAssetOwnerLoanAttributesWriteService,
	}
}

var _ loan.LoanCOBBusinessStep = (*LoanAccountOwnerTransferBusinessStep)(nil)

func (s *LoanAccountOwnerTransferBusinessStep) Execute(loan *loandomain.Loan) (*loandomain.Loan, error) {
	loanID := loan.ID()
	log.Printf("debug: start processing loan ownership transfer business step for loan with Id [%d]", loanID)

	settlementDate := service.GetBusinessLocalDate()
	allStatuses := append(append([]investordata.ExternalTransferStatus{}, pendingStatuses...), buybackStatuses...)
	transferDataList, err := s.externalAssetOwnerTransferRepository.
		FindAllByLoanIDAndSettlementDateAndStatusInAndEffectiveDateToGreaterThanEqual(loanID, settlementDate, allStatuses, FutureDate99991231)
	if err != nil {
		return nil, err
	}
	size := len(transferDataList)

	if size == 2 {
		firstTransferStatus := transferDataList[0].Status()
		secondTransferStatus := transferDataList[1].Status()

		if s.delayedSettlementAttributeService.IsEnabled(loanID, loan.LoanProduct().ID()) {
			return nil, fmt.Errorf("Delayed Settlement enabled, but found 2 transfers of statuses: %s and %s",
				firstTransferStatus, secondTransferStatus)
		}

		if investordata.ExternalTransferStatusPending != firstTransferStatus ||
			investordata.ExternalTransferStatusBuyback != secondTransferStatus {
			return nil, fmt.Errorf("Illegal transfer found. Expected %s and %s, found: %s and %s",
				investordata.ExternalTransferStatusPending, investordata.ExternalTransferStatusBuyback,
				firstTransferStatus, secondTransferStatus)
		}
		if err := s.handleSameDaySaleAndBuyback(settlementDate, transferDataList, loan); err != nil {
			return nil, err
		}
	} else if size == 1 {
		transfer := transferDataList[0]
		if containsStatus(pendingStatuses, transfer.Status()) {
			if err := s.handleSale(loan, settlementDate, transfer); err != nil {
				return nil, err
			}
		} else if containsStatus(buybackStatuses, transfer.Status()) {
			if err := s.handleBuyback(loan, settlementDate, transfer); err != nil {
				return nil, err
			}
		}
	}

	log.Printf("debug: end processing loan ownership transfer business step for loan Id [%d]", loan.ID())
	return loan, nil
}

func (s *LoanAccountOwnerTransferBusinessStep) handleSale(loan *loandomain.Loan, settlementDate time.Time, externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) error {
	newExternalAssetOwnerTransfer, err := s.sellAssetOrDecline(loan, settlementDate, externalAssetOwnerTransfer)
	if err != nil {
		return err
	}

	s.businessEventNotifierService.NotifyPostBusinessEvent(
		investordomain.NewLoanOwnershipTransferBusinessEvent(newExternalAssetOwnerTransfer, loan))
	if investordata.ExternalTransferStatusDeclined != newExternalAssetOwnerTransfer.Status() {
		s.businessEventNotifierService.NotifyPostBusinessEvent(
			loanevent.NewLoanAccountSnapshotBusinessEvent(loan))
	}
	return nil
}

func (s *LoanAccountOwnerTransferBusinessStep) handleBuyback(loan *loandomain.Loan, settlementDate time.Time, buybackExternalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) error {
	expectedActiveStatus := determineExpectedActiveStatus(buybackExternalAssetOwnerTransfer)

	optActiveExternalAssetOwnerTransfer, err := s.externalAssetOwnerTransferRepository.
		FindOne(func(root, query, criteriaBuilder) interface{} {
			return criteriaBuilder.And(
				criteriaBuilder.Equal(root.Get("loanId"), loan.ID()),
				criteriaBuilder.Equal(root.Get("owner"), buybackExternalAssetOwnerTransfer.Owner()),
				criteriaBuilder.Equal(root.Get("status"), expectedActiveStatus),
				criteriaBuilder.Equal(root.Get("effectiveDateTo"), FutureDate99991231),
			)
		})
	if err != nil {
		return err
	}

	var newExternalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer
	if optActiveExternalAssetOwnerTransfer == nil {
		newExternalAssetOwnerTransfer, err = s.createNewEntryAndExpireOldEntry(settlementDate, buybackExternalAssetOwnerTransfer,
			investordata.ExternalTransferStatusCancelled, investordata.ExternalTransferSubStatusUnsold, settlementDate, settlementDate)
		if err != nil {
			return err
		}
	} else {
		newExternalAssetOwnerTransfer, err = s.buybackAsset(loan, settlementDate, buybackExternalAssetOwnerTransfer,
			optActiveExternalAssetOwnerTransfer)
		if err != nil {
			return err
		}
	}
	s.businessEventNotifierService.NotifyPostBusinessEvent(
		investordomain.NewLoanOwnershipTransferBusinessEvent(newExternalAssetOwnerTransfer, loan))
	s.businessEventNotifierService.NotifyPostBusinessEvent(
		loanevent.NewLoanAccountSnapshotBusinessEvent(loan))
	return nil
}

func (s *LoanAccountOwnerTransferBusinessStep) buybackAsset(loan *loandomain.Loan, settlementDate time.Time, buybackExternalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer, activeExternalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) (*investordomain.ExternalAssetOwnerTransfer, error) {
	activeExternalAssetOwnerTransfer.SetEffectiveDateTo(settlementDate)
	buybackExternalAssetOwnerTransfer.SetEffectiveDateTo(settlementDate)
	buybackExternalAssetOwnerTransfer.SetExternalAssetOwnerTransferDetails(
		s.createAssetOwnerTransferDetails(loan, buybackExternalAssetOwnerTransfer))
	if _, err := s.externalAssetOwnerTransferRepository.Save(activeExternalAssetOwnerTransfer); err != nil {
		return nil, err
	}
	saved, err := s.externalAssetOwnerTransferRepository.Save(buybackExternalAssetOwnerTransfer)
	if err != nil {
		return nil, err
	}
	if err := s.externalAssetOwnerTransferLoanMappingRepository.DeleteByLoanIDAndOwnerTransfer(loan.ID(), activeExternalAssetOwnerTransfer); err != nil {
		return nil, err
	}
	if err := s.loanJournalEntryPoster.PostJournalEntriesForExternalOwnerTransfer(loan, saved, nil); err != nil {
		return nil, err
	}
	return saved, nil
}

func (s *LoanAccountOwnerTransferBusinessStep) sellAssetOrDecline(loan *loandomain.Loan, settlementDate time.Time, externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) (*investordomain.ExternalAssetOwnerTransfer, error) {
	transferable, err := s.loanTransferabilityService.IsTransferable(loan, externalAssetOwnerTransfer)
	if err != nil {
		return nil, err
	}
	if !transferable {
		// Validation fails. Decline asset sell.
		declinedSubStatus, err := s.loanTransferabilityService.GetDeclinedSubStatus(loan)
		if err != nil {
			return nil, err
		}
		return s.declinePendingEntry(loan, settlementDate, externalAssetOwnerTransfer, declinedSubStatus)
	}

	newExternalAssetOwnerTransfer, err := s.sellAsset(loan, settlementDate, externalAssetOwnerTransfer)
	if err != nil {
		return nil, err
	}
	if err := s.createActiveMapping(loan.ID(), newExternalAssetOwnerTransfer); err != nil {
		return nil, err
	}
	newExternalAssetOwnerTransfer.SetExternalAssetOwnerTransferDetails(
		s.createAssetOwnerTransferDetails(loan, newExternalAssetOwnerTransfer))
	return newExternalAssetOwnerTransfer, nil
}

func (s *LoanAccountOwnerTransferBusinessStep) sellAsset(loan *loandomain.Loan, settlementDate time.Time, externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) (*investordomain.ExternalAssetOwnerTransfer, error) {
	if err := s.externalAssetOwnerLoanAttributesWriteService.CopyLoanProductAttributesIfAbsent(loan, externalAssetOwnerTransfer); err != nil {
		return nil, err
	}

	// Link the remaining deferred income amortization to the current owner before the
	// loan <-> owner mapping is removed for the transfer.
	if err := s.recognizeRemainingDeferredIncomeOnLoanSale(loan, settlementDate); err != nil {
		return nil, err
	}

	previousOwner, err := s.determinePreviousOwnerAndCleanupIfNeeded(loan, settlementDate, externalAssetOwnerTransfer)
	if err != nil {
		return nil, err
	}
	activeStatus := determineActiveStatus(externalAssetOwnerTransfer)

	newTransfer, err := s.activatePendingEntry(settlementDate, externalAssetOwnerTransfer, activeStatus, previousOwner)
	if err != nil {
		return nil, err
	}

	if err := s.loanJournalEntryPoster.PostJournalEntriesForExternalOwnerTransfer(loan, newTransfer, previousOwner); err != nil {
		return nil, err
	}
	return newTransfer, nil
}

func (s *LoanAccountOwnerTransferBusinessStep) recognizeRemainingDeferredIncomeOnLoanSale(loan *loandomain.Loan, settlementDate time.Time) error {
	loanProductRelatedDetail := loan.LoanProductRelatedDetail()
	if loanProductRelatedDetail == nil {
		return nil
	}
	if loanProductRelatedDetail.IsEnableIncomeCapitalization() {
		if err := s.loanCapitalizedIncomeAmortizationProcessingService.ProcessCapitalizedIncomeAmortizationOnLoanSale(loan, settlementDate, true); err != nil {
			return err
		}
	}
	if loanProductRelatedDetail.IsEnableBuyDownFee() {
		if err := s.loanBuyDownFeeAmortizationProcessingService.ProcessBuyDownFeeAmortizationOnLoanSale(loan, settlementDate, true); err != nil {
			return err
		}
	}
	return nil
}

func (s *LoanAccountOwnerTransferBusinessStep) determinePreviousOwnerAndCleanupIfNeeded(loan *loandomain.Loan, settlementDate time.Time, externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) (*investordomain.ExternalAssetOwner, error) {
	if !s.delayedSettlementAttributeService.IsSaleUnderDelayedSettlement(externalAssetOwnerTransfer) ||
		investordata.ExternalTransferStatusPendingIntermediate == externalAssetOwnerTransfer.Status() {
		// Use the loan mapping as the source of truth for the current owner.
		// If a mapping exists, this is an owner-to-owner transfer — expire the current active and clean up.
		return s.expireCurrentOwnerIfPresent(loan, settlementDate)
	}

	// When delayed settlement is enabled and asset is sold from intermediate to investor,
	// the intermediate is the previous owner.
	activeIntermediateTransfer, err := s.getActiveIntermediateOrThrow(loan)
	if err != nil {
		return nil, err
	}
	if err := s.expireTransfer(settlementDate, activeIntermediateTransfer); err != nil {
		return nil, err
	}
	if err := s.externalAssetOwnerTransferLoanMappingRepository.DeleteByLoanIDAndOwnerTransfer(loan.ID(), activeIntermediateTransfer); err != nil {
		return nil, err
	}
	return activeIntermediateTransfer.Owner(), nil
}

func (s *LoanAccountOwnerTransferBusinessStep) expireCurrentOwnerIfPresent(loan *loandomain.Loan, settlementDate time.Time) (*investordomain.ExternalAssetOwner, error) {
	activeTransfer, err := s.externalAssetOwnerTransferRepository.FindActiveByLoanID(loan.ID())
	if err != nil {
		return nil, err
	}
	if activeTransfer != nil {
		if err := s.expireTransfer(settlementDate, activeTransfer); err != nil {
			return nil, err
		}
		if err := s.externalAssetOwnerTransferLoanMappingRepository.DeleteByLoanIDAndOwnerTransfer(loan.ID(), activeTransfer); err != nil {
			return nil, err
		}
		return activeTransfer.Owner(), nil
	}
	// Internal-to-external transfer: no previous external owner
	return nil, nil
}

func determineActiveStatus(externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) investordata.ExternalTransferStatus {
	if investordata.ExternalTransferStatusPendingIntermediate == externalAssetOwnerTransfer.Status() {
		return investordata.ExternalTransferStatusActiveIntermediate
	}
	return investordata.ExternalTransferStatusActive
}

func (s *LoanAccountOwnerTransferBusinessStep) getActiveIntermediateOrThrow(loan *loandomain.Loan) (*investordomain.ExternalAssetOwnerTransfer, error) {
	optionalActiveIntermediateTransfer, err := s.findActiveIntermediateTransfer(loan)
	if err != nil {
		return nil, err
	}
	if optionalActiveIntermediateTransfer == nil {
		return nil, errors.New("Expected a effective transfer of ACTIVE_INTERMEDIATE status to be present.")
	}
	return optionalActiveIntermediateTransfer, nil
}

func (s *LoanAccountOwnerTransferBusinessStep) findActiveIntermediateTransfer(loan *loandomain.Loan) (*investordomain.ExternalAssetOwnerTransfer, error) {
	return s.externalAssetOwnerTransferRepository.
		FindOne(func(root, query, criteriaBuilder) interface{} {
			return criteriaBuilder.And(
				criteriaBuilder.Equal(root.Get("loanId"), loan.ID()),
				criteriaBuilder.Equal(root.Get("status"), investordata.ExternalTransferStatusActiveIntermediate),
				criteriaBuilder.Equal(root.Get("effectiveDateTo"), FutureDate99991231),
			)
		})
}

func (s *LoanAccountOwnerTransferBusinessStep) createAssetOwnerTransferDetails(loan *loandomain.Loan, externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) *investordomain.ExternalAssetOwnerTransferDetails {
	details := &investordomain.ExternalAssetOwnerTransferDetails{}
	details.SetExternalAssetOwnerTransfer(externalAssetOwnerTransfer)
	details.SetTotalPrincipalOutstanding(loan.Summary().TotalPrincipalOutstanding())
	// We have different strategies to calculate outstanding interest
	interestAmount, err := s.externalAssetOwnerTransferOutstandingInterestCalculation.CalculateOutstandingInterest(loan)
	if err == nil {
		details.SetTotalInterestOutstanding(interestAmount)
	}
	details.SetTotalFeeChargesOutstanding(loan.Summary().TotalFeeChargesOutstanding())
	details.SetTotalPenaltyChargesOutstanding(loan.Summary().TotalPenaltyChargesOutstanding())
	details.SetTotalOverpaid(loan.TotalOverpaid())
	return details
}

func (s *LoanAccountOwnerTransferBusinessStep) createActiveMapping(loanID int64, externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) error {
	externalAssetOwnerTransferLoanMapping := &investordomain.ExternalAssetOwnerTransferLoanMapping{}
	externalAssetOwnerTransferLoanMapping.SetLoanID(loanID)
	externalAssetOwnerTransferLoanMapping.SetOwnerTransfer(externalAssetOwnerTransfer)
	_, err := s.externalAssetOwnerTransferLoanMappingRepository.Save(externalAssetOwnerTransferLoanMapping)
	return err
}

func (s *LoanAccountOwnerTransferBusinessStep) handleSameDaySaleAndBuyback(settlementDate time.Time, transferDataList []*investordomain.ExternalAssetOwnerTransfer, loan *loandomain.Loan) error {
	cancelledPendingTransfer, err := s.cancelTransfer(settlementDate, transferDataList[0])
	if err != nil {
		return err
	}
	cancelledBuybackTransfer, err := s.cancelTransfer(settlementDate, transferDataList[1])
	if err != nil {
		return err
	}
	s.businessEventNotifierService.NotifyPostBusinessEvent(
		investordomain.NewLoanOwnershipTransferBusinessEvent(cancelledPendingTransfer, loan))
	s.businessEventNotifierService.NotifyPostBusinessEvent(
		investordomain.NewLoanOwnershipTransferBusinessEvent(cancelledBuybackTransfer, loan))
	return nil
}

func (s *LoanAccountOwnerTransferBusinessStep) cancelTransfer(settlementDate time.Time, externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) (*investordomain.ExternalAssetOwnerTransfer, error) {
	return s.createNewEntryAndExpireOldEntry(settlementDate, externalAssetOwnerTransfer,
		investordata.ExternalTransferStatusCancelled, investordata.ExternalTransferSubStatusSamedayTransfers,
		settlementDate, settlementDate)
}

func (s *LoanAccountOwnerTransferBusinessStep) activatePendingEntry(settlementDate time.Time, pendingTransfer *investordomain.ExternalAssetOwnerTransfer, activeStatus investordata.ExternalTransferStatus, previousOwner *investordomain.ExternalAssetOwner) (*investordomain.ExternalAssetOwnerTransfer, error) {
	effectiveFrom := settlementDate.AddDate(0, 0, 1)
	return s.createNewEntryAndExpireOldEntry(settlementDate, pendingTransfer, activeStatus, nil, effectiveFrom, FutureDate99991231, previousOwner)
}

func (s *LoanAccountOwnerTransferBusinessStep) declinePendingEntry(loan *loandomain.Loan, settlementDate time.Time, pendingTransfer *investordomain.ExternalAssetOwnerTransfer, subStatus investordata.ExternalTransferSubStatus) (*investordomain.ExternalAssetOwnerTransfer, error) {
	return s.createNewEntryAndExpireOldEntry(settlementDate, pendingTransfer,
		investordata.ExternalTransferStatusDeclined, subStatus, settlementDate, settlementDate)
}

func (s *LoanAccountOwnerTransferBusinessStep) createNewEntryAndExpireOldEntry(settlementDate time.Time, externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer, status investordata.ExternalTransferStatus, subStatus investordata.ExternalTransferSubStatus, effectiveDateFrom, effectiveDateTo time.Time) (*investordomain.ExternalAssetOwnerTransfer, error) {
	return s.createNewEntryAndExpireOldEntry(settlementDate, externalAssetOwnerTransfer, status, subStatus, effectiveDateFrom, effectiveDateTo, nil)
}

func (s *LoanAccountOwnerTransferBusinessStep) createNewEntryAndExpireOldEntry(settlementDate time.Time, externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer, status investordata.ExternalTransferStatus, subStatus investordata.ExternalTransferSubStatus, effectiveDateFrom, effectiveDateTo time.Time, previousOwner *investordomain.ExternalAssetOwner) (*investordomain.ExternalAssetOwnerTransfer, error) {
	newExternalAssetOwnerTransfer := &investordomain.ExternalAssetOwnerTransfer{}
	newExternalAssetOwnerTransfer.SetOwner(externalAssetOwnerTransfer.Owner())
	newExternalAssetOwnerTransfer.SetExternalID(externalAssetOwnerTransfer.ExternalID())
	newExternalAssetOwnerTransfer.SetStatus(status)
	newExternalAssetOwnerTransfer.SetSubStatus(subStatus)
	newExternalAssetOwnerTransfer.SetSettlementDate(settlementDate)
	newExternalAssetOwnerTransfer.SetLoanID(externalAssetOwnerTransfer.LoanID())
	newExternalAssetOwnerTransfer.SetExternalLoanID(externalAssetOwnerTransfer.ExternalLoanID())
	newExternalAssetOwnerTransfer.SetExternalGroupID(externalAssetOwnerTransfer.ExternalGroupID())
	newExternalAssetOwnerTransfer.SetPurchasePriceRatio(externalAssetOwnerTransfer.PurchasePriceRatio())
	newExternalAssetOwnerTransfer.SetEffectiveDateFrom(effectiveDateFrom)
	newExternalAssetOwnerTransfer.SetEffectiveDateTo(effectiveDateTo)
	if previousOwner != nil {
		newExternalAssetOwnerTransfer.SetPreviousOwner(previousOwner)
	} else {
		newExternalAssetOwnerTransfer.SetPreviousOwner(externalAssetOwnerTransfer.PreviousOwner())
	}

	if err := s.expireTransfer(settlementDate, externalAssetOwnerTransfer); err != nil {
		return nil, err
	}

	return s.externalAssetOwnerTransferRepository.Save(newExternalAssetOwnerTransfer)
}

func (s *LoanAccountOwnerTransferBusinessStep) expireTransfer(settlementDate time.Time, externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) error {
	externalAssetOwnerTransfer.SetEffectiveDateTo(settlementDate)
	_, err := s.externalAssetOwnerTransferRepository.Save(externalAssetOwnerTransfer)
	return err
}

func determineExpectedActiveStatus(buybackExternalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) investordata.ExternalTransferStatus {
	if investordata.ExternalTransferStatusBuybackIntermediate == buybackExternalAssetOwnerTransfer.Status() {
		return investordata.ExternalTransferStatusActiveIntermediate
	}
	return investordata.ExternalTransferStatusActive
}

func (s *LoanAccountOwnerTransferBusinessStep) EnumStyledName() string {
	return "EXTERNAL_ASSET_OWNER_TRANSFER"
}

func (s *LoanAccountOwnerTransferBusinessStep) HumanReadableName() string {
	return "Execute external asset owner transfer"
}

func containsStatus(statuses []investordata.ExternalTransferStatus, status investordata.ExternalTransferStatus) bool {
	for _, s := range statuses {
		if s == status {
			return true
		}
	}
	return false
}
