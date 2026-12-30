package service

import (
	"errors"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/infrastructure/event/business/service"
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
	loanservice "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/service"
	"github.com/shopspring/decimal"
)

// LoanAccountOwnerTransferServiceImpl implements LoanAccountOwnerTransferService.
type LoanAccountOwnerTransferServiceImpl struct {
	externalAssetOwnerTransferRepository                     investordomain.ExternalAssetOwnerTransferRepository
	externalAssetOwnerTransferLoanMappingRepository          investordomain.ExternalAssetOwnerTransferLoanMappingRepository
	loanJournalEntryPoster                                   loanservice.LoanJournalEntryPoster
	businessEventNotifierService                             eventservice.BusinessEventNotifierService
	externalAssetOwnerTransferOutstandingInterestCalculation *ExternalAssetOwnerTransferOutstandingInterestCalculation
}

var futureDate99991231 = time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)

func NewLoanAccountOwnerTransferServiceImpl(
	externalAssetOwnerTransferRepository investordomain.ExternalAssetOwnerTransferRepository,
	externalAssetOwnerTransferLoanMappingRepository investordomain.ExternalAssetOwnerTransferLoanMappingRepository,
	loanJournalEntryPoster loanservice.LoanJournalEntryPoster,
	businessEventNotifierService eventservice.BusinessEventNotifierService,
	externalAssetOwnerTransferOutstandingInterestCalculation *ExternalAssetOwnerTransferOutstandingInterestCalculation,
) *LoanAccountOwnerTransferServiceImpl {
	return &LoanAccountOwnerTransferServiceImpl{
		externalAssetOwnerTransferRepository:                     externalAssetOwnerTransferRepository,
		externalAssetOwnerTransferLoanMappingRepository:          externalAssetOwnerTransferLoanMappingRepository,
		loanJournalEntryPoster:                                   loanJournalEntryPoster,
		businessEventNotifierService:                             businessEventNotifierService,
		externalAssetOwnerTransferOutstandingInterestCalculation: externalAssetOwnerTransferOutstandingInterestCalculation,
	}
}

var _ LoanAccountOwnerTransferService = (*LoanAccountOwnerTransferServiceImpl)(nil)

func (s *LoanAccountOwnerTransferServiceImpl) HandleLoanClosedOrOverpaid(loan *loandomain.Loan) error {
	loanID := loan.ID()
	transferDataList, err := s.findAllPendingOrBuybackOrIntermediateTransfers(loanID)
	if err != nil {
		return err
	}

	if len(transferDataList) > 1 {
		if isSameDayTransfers(transferDataList) {
			for _, transfer := range transferDataList {
				if err := s.cancelTransfer(loan, transfer, investordata.ExternalTransferSubStatusSamedayTransfers); err != nil {
					return err
				}
			}
		} else {
			// decline first and cancel the rest
			if err := s.declineTransfer(loan, transferDataList[0]); err != nil {
				return err
			}
			for _, transfer := range transferDataList[1:] {
				if err := s.cancelTransfer(loan, transfer, investordata.ExternalTransferSubStatusUnsold); err != nil {
					return err
				}
			}
		}
	} else if len(transferDataList) == 1 {
		transfer := transferDataList[0]
		if investordata.ExternalTransferStatusPending == transfer.Status() ||
			investordata.ExternalTransferStatusPendingIntermediate == transfer.Status() {
			if err := s.declineTransfer(loan, transfer); err != nil {
				return err
			}
		} else if investordata.ExternalTransferStatusBuyback == transfer.Status() ||
			investordata.ExternalTransferStatusBuybackIntermediate == transfer.Status() {
			if err := s.executePendingBuybackTransfer(loan, transfer); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *LoanAccountOwnerTransferServiceImpl) cancelTransfer(loan *loandomain.Loan, pendingTransfer *investordomain.ExternalAssetOwnerTransfer, subStatus investordata.ExternalTransferSubStatus) error {
	if err := s.updatePendingTransfer(pendingTransfer); err != nil {
		return err
	}
	cancelledTransfer, err := s.createCancelledTransfer(pendingTransfer, subStatus)
	if err != nil {
		return err
	}

	s.businessEventNotifierService.NotifyPostBusinessEvent(
		investordomain.NewLoanOwnershipTransferBusinessEvent(cancelledTransfer, loan))
	return nil
}

func (s *LoanAccountOwnerTransferServiceImpl) declineTransfer(loan *loandomain.Loan, pendingTransfer *investordomain.ExternalAssetOwnerTransfer) error {
	declinedSaleTransfer, err := s.createDeclinedTransfer(pendingTransfer, loan)
	if err != nil {
		return err
	}
	if err := s.updatePendingTransfer(pendingTransfer); err != nil {
		return err
	}

	s.businessEventNotifierService.NotifyPostBusinessEvent(
		investordomain.NewLoanOwnershipTransferBusinessEvent(declinedSaleTransfer, loan))
	return nil
}

func (s *LoanAccountOwnerTransferServiceImpl) executePendingBuybackTransfer(loan *loandomain.Loan, buybackTransfer *investordomain.ExternalAssetOwnerTransfer) error {
	activeTransfer, err := s.findActiveOrActiveIntermediateTransfer(loan, buybackTransfer)
	if err != nil {
		return err
	}
	if err := s.updateActiveTransfer(activeTransfer); err != nil {
		return err
	}
	buybackTransfer, err = s.updatePendingBuybackTransfer(loan, buybackTransfer)
	if err != nil {
		return err
	}

	if err := s.externalAssetOwnerTransferLoanMappingRepository.DeleteByLoanIDAndOwnerTransfer(loan.ID(), activeTransfer); err != nil {
		return err
	}
	if err := s.loanJournalEntryPoster.PostJournalEntriesForExternalOwnerTransfer(loan, buybackTransfer, nil); err != nil {
		return err
	}

	s.businessEventNotifierService.NotifyPostBusinessEvent(
		investordomain.NewLoanOwnershipTransferBusinessEvent(buybackTransfer, loan))
	s.businessEventNotifierService.NotifyPostBusinessEvent(
		loanevent.NewLoanAccountSnapshotBusinessEvent(loan))
	return nil
}

func (s *LoanAccountOwnerTransferServiceImpl) createCancelledTransfer(pendingTransfer *investordomain.ExternalAssetOwnerTransfer, subStatus investordata.ExternalTransferSubStatus) (*investordomain.ExternalAssetOwnerTransfer, error) {
	businessDate := service.GetBusinessLocalDate()
	cancelledTransfer := &investordomain.ExternalAssetOwnerTransfer{}
	cancelledTransfer.SetOwner(pendingTransfer.Owner())
	cancelledTransfer.SetExternalID(pendingTransfer.ExternalID())
	cancelledTransfer.SetExternalGroupID(pendingTransfer.ExternalGroupID())
	cancelledTransfer.SetStatus(investordata.ExternalTransferStatusCancelled)
	cancelledTransfer.SetSubStatus(&subStatus)
	cancelledTransfer.SetSettlementDate(pendingTransfer.SettlementDate())
	cancelledTransfer.SetLoanID(pendingTransfer.LoanID())
	cancelledTransfer.SetExternalLoanID(pendingTransfer.ExternalLoanID())
	cancelledTransfer.SetPurchasePriceRatio(pendingTransfer.PurchasePriceRatio())
	cancelledTransfer.SetEffectiveDateFrom(businessDate)
	cancelledTransfer.SetEffectiveDateTo(businessDate)
	return s.externalAssetOwnerTransferRepository.Save(cancelledTransfer)
}

func (s *LoanAccountOwnerTransferServiceImpl) createDeclinedTransfer(pendingSaleTransfer *investordomain.ExternalAssetOwnerTransfer, loan *loandomain.Loan) (*investordomain.ExternalAssetOwnerTransfer, error) {
	businessDate := service.GetBusinessLocalDate()
	declinedTransfer := &investordomain.ExternalAssetOwnerTransfer{}
	declinedTransfer.SetOwner(pendingSaleTransfer.Owner())
	declinedTransfer.SetExternalID(pendingSaleTransfer.ExternalID())
	declinedTransfer.SetExternalGroupID(pendingSaleTransfer.ExternalGroupID())
	declinedTransfer.SetStatus(investordata.ExternalTransferStatusDeclined)
	if isBiggerThanZero(loan.TotalOverpaid()) {
		declinedTransfer.SetSubStatus(&investordata.ExternalTransferSubStatusBalanceNegative)
	} else {
		declinedTransfer.SetSubStatus(&investordata.ExternalTransferSubStatusBalanceZero)
	}
	declinedTransfer.SetSettlementDate(pendingSaleTransfer.SettlementDate())
	declinedTransfer.SetLoanID(pendingSaleTransfer.LoanID())
	declinedTransfer.SetExternalLoanID(pendingSaleTransfer.ExternalLoanID())
	declinedTransfer.SetPurchasePriceRatio(pendingSaleTransfer.PurchasePriceRatio())
	declinedTransfer.SetEffectiveDateFrom(businessDate)
	declinedTransfer.SetEffectiveDateTo(businessDate)
	return s.externalAssetOwnerTransferRepository.Save(declinedTransfer)
}

func (s *LoanAccountOwnerTransferServiceImpl) updatePendingTransfer(pendingTransfer *investordomain.ExternalAssetOwnerTransfer) error {
	pendingTransfer.SetEffectiveDateTo(service.GetBusinessLocalDate())
	_, err := s.externalAssetOwnerTransferRepository.Save(pendingTransfer)
	return err
}

func (s *LoanAccountOwnerTransferServiceImpl) updatePendingBuybackTransfer(loan *loandomain.Loan, buybackTransfer *investordomain.ExternalAssetOwnerTransfer) (*investordomain.ExternalAssetOwnerTransfer, error) {
	buybackTransfer.SetEffectiveDateTo(service.GetBusinessLocalDate())
	details, err := s.createAssetOwnerTransferDetails(loan, buybackTransfer)
	if err != nil {
		return nil, err
	}
	buybackTransfer.SetExternalAssetOwnerTransferDetails(details)
	return s.externalAssetOwnerTransferRepository.Save(buybackTransfer)
}

func (s *LoanAccountOwnerTransferServiceImpl) updateActiveTransfer(activeTransfer *investordomain.ExternalAssetOwnerTransfer) error {
	activeTransfer.SetEffectiveDateTo(service.GetBusinessLocalDate())
	_, err := s.externalAssetOwnerTransferRepository.Save(activeTransfer)
	return err
}

func (s *LoanAccountOwnerTransferServiceImpl) createAssetOwnerTransferDetails(loan *loandomain.Loan, externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) (*investordomain.ExternalAssetOwnerTransferDetails, error) {
	details := &investordomain.ExternalAssetOwnerTransferDetails{}
	details.SetExternalAssetOwnerTransfer(externalAssetOwnerTransfer)
	details.SetTotalPrincipalOutstanding(loan.Summary().TotalPrincipalOutstanding())
	// We have different strategies to calculate outstanding interest
	interestAmount, err := s.externalAssetOwnerTransferOutstandingInterestCalculation.CalculateOutstandingInterest(loan)
	if err != nil {
		return nil, err
	}
	details.SetTotalInterestOutstanding(interestAmount)
	details.SetTotalFeeChargesOutstanding(loan.Summary().TotalFeeChargesOutstanding())
	details.SetTotalPenaltyChargesOutstanding(loan.Summary().TotalPenaltyChargesOutstanding())
	details.SetTotalOverpaid(loan.TotalOverpaid())
	return details, nil
}

func (s *LoanAccountOwnerTransferServiceImpl) findActiveOrActiveIntermediateTransfer(loan *loandomain.Loan, buybackTransfer *investordomain.ExternalAssetOwnerTransfer) (*investordomain.ExternalAssetOwnerTransfer, error) {
	transfer, err := s.externalAssetOwnerTransferRepository.FindOneByLoanIDAndOwnerAndStatusInAndEffectiveDateTo(
		loan.ID(), buybackTransfer.Owner(),
		[]investordata.ExternalTransferStatus{investordata.ExternalTransferStatusActive, investordata.ExternalTransferStatusActiveIntermediate},
		futureDate99991231)
	if err != nil {
		return nil, err
	}
	if transfer == nil {
		return nil, errors.New("no active or active intermediate transfer found")
	}
	return transfer, nil
}

func (s *LoanAccountOwnerTransferServiceImpl) findAllPendingOrBuybackOrIntermediateTransfers(loanID int64) ([]*investordomain.ExternalAssetOwnerTransfer, error) {
	return s.externalAssetOwnerTransferRepository.FindAllByLoanIDAndStatusInAndEffectiveDateTo(
		loanID,
		[]investordata.ExternalTransferStatus{
			investordata.ExternalTransferStatusPending,
			investordata.ExternalTransferStatusBuyback,
			investordata.ExternalTransferStatusPendingIntermediate,
			investordata.ExternalTransferStatusBuybackIntermediate,
		},
		futureDate99991231)
}

func isBiggerThanZero(loanTotalOverpaid *decimal.Decimal) bool {
	if loanTotalOverpaid == nil {
		return false
	}
	return loanTotalOverpaid.Compare(decimal.Zero) > 0
}

func isSameDayTransfers(transferDataList []*investordomain.ExternalAssetOwnerTransfer) bool {
	seen := make(map[time.Time]struct{})
	for _, t := range transferDataList {
		seen[t.SettlementDate()] = struct{}{}
	}
	return len(seen) == 1
}
