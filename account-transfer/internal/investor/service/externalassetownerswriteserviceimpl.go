package service

import (
	"fmt"
	"strconv"
	"time"

	"github.com/jbkolaka/fineract-go/batch-cob/internal/cob/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/jpa"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	investorexception "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/exception"
	investorserialization "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/serialization"
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
	loandomexception "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/exception"
)

// ExternalAssetOwnersWriteServiceImpl implements ExternalAssetOwnersWriteService.
type ExternalAssetOwnersWriteServiceImpl struct {
	externalAssetOwnerTransferRepository         investordomain.ExternalAssetOwnerTransferRepository
	externalAssetOwnerRepository                 investordomain.ExternalAssetOwnerRepository
	fromAPIJSONHelper                            *serialization.FromJSONHelper
	loanRepository                               loandomain.LoanRepository
	delayedSettlementAttributeService            DelayedSettlementAttributeService
	configurationDomainService                   configurationdomain.ConfigurationDomainService
	externalAssetOwnersReadService               ExternalAssetOwnersReadService
	externalAssetOwnerValidator                  *investorserialization.ExternalAssetOwnerValidator
	externalAssetOwnerHelper                     ExternalAssetOwnerHelper
	externalAssetOwnerLoanAttributesWriteService ExternalAssetOwnerLoanAttributesWriteService
}

var (
	futureDate99991231 = time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)

	buybackReadyStatuses = []investordata.ExternalTransferStatus{
		investordata.ExternalTransferStatusPending,
		investordata.ExternalTransferStatusActive,
	}

	buybackReadyStatusesForDelayedSettlement = []investordata.ExternalTransferStatus{
		investordata.ExternalTransferStatusActiveIntermediate,
		investordata.ExternalTransferStatusActive,
	}
)

const sqlStateIntegrityConstraintViolation = "23"

func NewExternalAssetOwnersWriteServiceImpl(
	externalAssetOwnerTransferRepository investordomain.ExternalAssetOwnerTransferRepository,
	externalAssetOwnerRepository investordomain.ExternalAssetOwnerRepository,
	fromAPIJSONHelper *serialization.FromJSONHelper,
	loanRepository loandomain.LoanRepository,
	delayedSettlementAttributeService DelayedSettlementAttributeService,
	configurationDomainService configurationdomain.ConfigurationDomainService,
	externalAssetOwnersReadService ExternalAssetOwnersReadService,
	externalAssetOwnerValidator *investorserialization.ExternalAssetOwnerValidator,
	externalAssetOwnerHelper ExternalAssetOwnerHelper,
	externalAssetOwnerLoanAttributesWriteService ExternalAssetOwnerLoanAttributesWriteService,
) *ExternalAssetOwnersWriteServiceImpl {
	return &ExternalAssetOwnersWriteServiceImpl{
		externalAssetOwnerTransferRepository:         externalAssetOwnerTransferRepository,
		externalAssetOwnerRepository:                 externalAssetOwnerRepository,
		fromAPIJSONHelper:                            fromAPIJSONHelper,
		loanRepository:                               loanRepository,
		delayedSettlementAttributeService:            delayedSettlementAttributeService,
		configurationDomainService:                   configurationDomainService,
		externalAssetOwnersReadService:               externalAssetOwnersReadService,
		externalAssetOwnerValidator:                  externalAssetOwnerValidator,
		externalAssetOwnerHelper:                     externalAssetOwnerHelper,
		externalAssetOwnerLoanAttributesWriteService: externalAssetOwnerLoanAttributesWriteService,
	}
}

var _ ExternalAssetOwnersWriteService = (*ExternalAssetOwnersWriteServiceImpl)(nil)

func (s *ExternalAssetOwnersWriteServiceImpl) IntermediarySaleLoanByLoanID(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	loanID := command.LoanID()
	if err := s.externalAssetOwnerLoanAttributesWriteService.LockLoanLevelCopy(loanID); err != nil {
		return nil, err
	}
	json, err := s.fromAPIJSONHelper.Parse(command.JSON())
	if err != nil {
		return nil, err
	}
	if err := s.validateIntermediarySaleRequestBody(command.JSON()); err != nil {
		return nil, err
	}
	loanDataForExternalTransfer, err := s.fetchAndValidateLoanDataForExternalTransfer(loanID)
	if err != nil {
		return nil, err
	}
	enabled, err := s.delayedSettlementAttributeService.IsEnabled(loanID, loanDataForExternalTransfer.LoanProductID())
	if err != nil {
		return nil, err
	}
	if !enabled {
		return nil, investorexception.NewExternalAssetOwnerInitiateTransferException(
			fmt.Sprintf("Delayed Settlement Configuration is not enabled for the loan product: %s",
				loanDataForExternalTransfer.LoanProductShortName()))
	}
	externalID, err := s.getTransferExternalIDFromJSON(json)
	if err != nil {
		return nil, err
	}
	if err := s.validateExternalID(externalID); err != nil {
		return nil, err
	}
	if err := s.validateLoanStatusIntermediarySale(loanDataForExternalTransfer); err != nil {
		return nil, err
	}
	intermediarySaleTransfer, err := s.createIntermediarySaleTransfer(loanID, json, loanDataForExternalTransfer.ExternalID())
	if err != nil {
		return nil, err
	}
	if err := s.validateIntermediarySale(intermediarySaleTransfer); err != nil {
		return nil, err
	}
	if _, err := s.externalAssetOwnerTransferRepository.SaveAndFlush(intermediarySaleTransfer); err != nil {
		return nil, err
	}
	return s.buildResponseData(intermediarySaleTransfer), nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) SaleLoanByLoanID(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	if err := s.externalAssetOwnerLoanAttributesWriteService.LockLoanLevelCopy(command.LoanID()); err != nil {
		return nil, err
	}
	json, err := s.fromAPIJSONHelper.Parse(command.JSON())
	if err != nil {
		return nil, err
	}
	loanDataForExternalTransfer, err := s.fetchAndValidateLoanDataForExternalTransfer(command.LoanID())
	if err != nil {
		return nil, err
	}
	isDelayedSettlementEnabled, err := s.delayedSettlementAttributeService.IsEnabled(command.LoanID(), loanDataForExternalTransfer.LoanProductID())
	if err != nil {
		return nil, err
	}
	if err := s.validateSaleRequestBody(command.JSON()); err != nil {
		return nil, err
	}
	externalID, err := s.getTransferExternalIDFromJSON(json)
	if err != nil {
		return nil, err
	}
	if err := s.validateExternalID(externalID); err != nil {
		return nil, err
	}
	loanID := command.LoanID()
	if err := s.validateLoanStatus(loanDataForExternalTransfer, isDelayedSettlementEnabled); err != nil {
		return nil, err
	}
	externalAssetOwnerTransfer, err := s.createSaleTransfer(loanID, json, loanDataForExternalTransfer.ExternalID())
	if err != nil {
		return nil, err
	}
	if err := s.validateSale(externalAssetOwnerTransfer, isDelayedSettlementEnabled); err != nil {
		return nil, err
	}
	if _, err := s.externalAssetOwnerTransferRepository.SaveAndFlush(externalAssetOwnerTransfer); err != nil {
		return nil, err
	}
	return s.buildResponseData(externalAssetOwnerTransfer), nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) BuybackLoanByLoanID(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	json, err := s.fromAPIJSONHelper.Parse(command.JSON())
	if err != nil {
		return nil, err
	}
	if err := s.validateBuybackRequestBody(command.JSON()); err != nil {
		return nil, err
	}
	loanDataForExternalTransfer, err := s.fetchAndValidateLoanDataForExternalTransfer(command.LoanID())
	if err != nil {
		return nil, err
	}
	settlementDate, err := s.getSettlementDateFromJSON(json)
	if err != nil {
		return nil, err
	}
	externalID, err := s.getTransferExternalIDFromJSON(json)
	if err != nil {
		return nil, err
	}
	if err := s.validateSettlementDate(settlementDate); err != nil {
		return nil, err
	}
	if err := s.validateExternalID(externalID); err != nil {
		return nil, err
	}
	effectiveTransfer, err := s.fetchAndValidateEffectiveTransferForBuyback(loanDataForExternalTransfer, settlementDate)
	if err != nil {
		return nil, err
	}
	externalAssetOwnerTransfer := s.createBuybackTransfer(effectiveTransfer, settlementDate, externalID)
	if _, err := s.externalAssetOwnerTransferRepository.SaveAndFlush(externalAssetOwnerTransfer); err != nil {
		return nil, err
	}
	return s.buildResponseData(externalAssetOwnerTransfer), nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) validateExternalID(externalID *coredomain.ExternalID) error {
	alreadyExists, err := s.externalAssetOwnerTransferRepository.Exists(func(root *jpa.Root, query *jpa.CriteriaQuery, cb *jpa.CriteriaBuilder) interface{} {
		return cb.Equal(root.Get("externalId"), externalID)
	})
	if err != nil {
		return err
	}
	if alreadyExists {
		return investorexception.NewExternalAssetOwnerInitiateTransferException(
			fmt.Sprintf("Already existing an asset transfer with the provided transfer external id: %s", externalID.Value()))
	}
	return nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) fetchAndValidateLoanDataForExternalTransfer(loanID int64) (*cobdata.LoanDataForExternalTransfer, error) {
	loan, err := s.loanRepository.FindLoanDataForExternalTransferByLoanID(loanID)
	if err != nil {
		return nil, err
	}
	if loan == nil {
		return nil, loandomexception.NewLoanNotFoundException(loanID)
	}
	return loan, nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) CancelTransactionByID(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	externalAssetOwnerTransfer, err := s.fetchAndValidateEffectiveTransferForCancel(command.EntityID())
	if err != nil {
		return nil, err
	}
	externalAssetOwnerTransfer.SetEffectiveDateTo(service.GetBusinessLocalDate())
	cancelTransfer := createCancelTransfer(externalAssetOwnerTransfer)
	if _, err := s.externalAssetOwnerTransferRepository.Save(cancelTransfer); err != nil {
		return nil, err
	}
	if _, err := s.externalAssetOwnerTransferRepository.Save(externalAssetOwnerTransfer); err != nil {
		return nil, err
	}
	return s.buildResponseData(cancelTransfer), nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) validateEffectiveTransferForSale(effectiveTransfers []*investordomain.ExternalAssetOwnerTransfer) error {
	if len(effectiveTransfers) == 2 {
		return investorexception.NewExternalAssetOwnerInitiateTransferException("This loan cannot be sold, there is already an in progress transfer")
	} else if len(effectiveTransfers) == 1 {
		transfer := effectiveTransfers[0]
		transferStatus := transfer.Status()
		if investordata.ExternalTransferStatusPending == transferStatus {
			return investorexception.NewExternalAssetOwnerInitiateTransferException(
				"External asset owner transfer is already in PENDING state for this loan")
		}
		if investordata.ExternalTransferStatusActive != transferStatus {
			return investorexception.NewExternalAssetOwnerInitiateTransferException(
				fmt.Sprintf("This loan cannot be sold, because it is incorrect state! (transferId = %s)", strconv.FormatInt(transfer.ID(), 10)))
		}
	}
	return nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) validateEffectiveTransferForDelayedSettlementSale(effectiveTransfers []*investordomain.ExternalAssetOwnerTransfer) error {
	if len(effectiveTransfers) > 1 {
		return investorexception.NewExternalAssetOwnerInitiateTransferException("This loan cannot be sold, there is already an in progress transfer")
	} else if len(effectiveTransfers) == 1 {
		if investordata.ExternalTransferStatusActiveIntermediate != effectiveTransfers[0].Status() {
			return investorexception.NewExternalAssetOwnerInitiateTransferException(
				"This loan cannot be sold, because it is not in ACTIVE-INTERMEDIATE state.")
		}
	} else {
		return investorexception.NewExternalAssetOwnerInitiateTransferException("This loan cannot be sold, no effective transfer found.")
	}
	return nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) validateEffectiveTransferForIntermediarySale(externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) error {
	effectiveTransfers, err := s.externalAssetOwnerTransferRepository.FindEffectiveTransfersOrderByIDDesc(
		externalAssetOwnerTransfer.LoanID(), service.GetBusinessLocalDate())
	if err != nil {
		return err
	}

	if len(effectiveTransfers) > 1 {
		return investorexception.NewExternalAssetOwnerInitiateTransferException("This loan cannot be sold, there is already an in progress transfer")
	} else if len(effectiveTransfers) == 1 {
		transfer := effectiveTransfers[0]
		transferStatus := transfer.Status()
		if investordata.ExternalTransferStatusPendingIntermediate == transferStatus {
			return investorexception.NewExternalAssetOwnerInitiateTransferException(
				"External asset owner transfer is already in PENDING_INTERMEDIATE state for this loan")
		}
		if investordata.ExternalTransferStatusActive != transferStatus {
			return investorexception.NewExternalAssetOwnerInitiateTransferException(
				fmt.Sprintf("This loan cannot be sold, because it is incorrect state! (transferId = %s)", strconv.FormatInt(transfer.ID(), 10)))
		}
		// Owner-to-owner transfer with delayed settlement: allow intermediarySale when loan is currently
		// owned. The actual ownership switch happens atomically in the COB step.
	}
	return nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) fetchAndValidateEffectiveTransferForBuyback(loanDataForExternalTransfer *cobdata.LoanDataForExternalTransfer, settlementDate time.Time) (*investordomain.ExternalAssetOwnerTransfer, error) {
	enabled, err := s.delayedSettlementAttributeService.IsEnabled(loanDataForExternalTransfer.ID(), loanDataForExternalTransfer.LoanProductID())
	if err != nil {
		return nil, err
	}
	if enabled {
		return s.fetchAndValidateEffectiveTransferForBuybackWithDelayedSettlement(loanDataForExternalTransfer, settlementDate)
	}

	effectiveTransfers, err := s.externalAssetOwnerTransferRepository.FindEffectiveTransfersOrderByIDDesc(
		loanDataForExternalTransfer.ID(), service.GetBusinessLocalDate())
	if err != nil {
		return nil, err
	}

	if len(effectiveTransfers) == 0 {
		return nil, investorexception.NewExternalAssetOwnerInitiateTransferException(
			"This loan cannot be bought back, it is not owned by an external asset owner")
	} else if len(effectiveTransfers) == 2 {
		return nil, investorexception.NewExternalAssetOwnerInitiateTransferException(
			"This loan cannot be bought back, external asset owner buyback transfer is already in progress")
	} else if !containsExternalTransferStatus(buybackReadyStatuses, effectiveTransfers[0].Status()) {
		return nil, investorexception.NewExternalAssetOwnerInitiateTransferException(
			fmt.Sprintf("This loan cannot be bought back, effective transfer is not in right state: %s",
				effectiveTransfers[0].Status()))
	} else if service.IsBefore(settlementDate, effectiveTransfers[0].SettlementDate()) {
		return nil, investorexception.NewExternalAssetOwnerInitiateTransferException(
			fmt.Sprintf("This loan cannot be bought back, settlement date is earlier than effective transfer settlement date: %s",
				effectiveTransfers[0].SettlementDate()))
	}

	return effectiveTransfers[0], nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) fetchAndValidateEffectiveTransferForBuybackWithDelayedSettlement(loanDataForExternalTransfer *cobdata.LoanDataForExternalTransfer, settlementDate time.Time) (*investordomain.ExternalAssetOwnerTransfer, error) {
	effectiveTransfers, err := s.externalAssetOwnerTransferRepository.FindEffectiveTransfersOrderByIDDesc(
		loanDataForExternalTransfer.ID(), service.GetBusinessLocalDate())
	if err != nil {
		return nil, err
	}

	if len(effectiveTransfers) == 0 {
		return nil, investorexception.NewExternalAssetOwnerInitiateTransferException(
			"This loan cannot be bought back, it is not owned by an external asset owner")
	}

	effectiveTransferStatuses := make(map[investordata.ExternalTransferStatus]struct{})
	for _, t := range effectiveTransfers {
		effectiveTransferStatuses[t.Status()] = struct{}{}
	}

	if statusSetEquals(effectiveTransferStatuses,
		investordata.ExternalTransferStatusActiveIntermediate,
		investordata.ExternalTransferStatusPending) {
		return nil, investorexception.NewExternalAssetOwnerInitiateTransferException(
			"This loan cannot be bought back, external asset owner sale is pending")
	} else if statusSetEquals(effectiveTransferStatuses,
		investordata.ExternalTransferStatusActiveIntermediate,
		investordata.ExternalTransferStatusBuybackIntermediate) ||
		statusSetEquals(effectiveTransferStatuses,
			investordata.ExternalTransferStatusActive,
			investordata.ExternalTransferStatusBuyback) {
		return nil, investorexception.NewExternalAssetOwnerInitiateTransferException(
			"This loan cannot be bought back, external asset owner buyback transfer is already in progress")
	} else if !containsExternalTransferStatus(buybackReadyStatusesForDelayedSettlement, effectiveTransfers[0].Status()) {
		return nil, investorexception.NewExternalAssetOwnerInitiateTransferException(
			fmt.Sprintf("This loan cannot be bought back, effective transfer is not in right state: %s",
				effectiveTransfers[0].Status()))
	} else if service.IsBefore(settlementDate, effectiveTransfers[0].SettlementDate()) {
		return nil, investorexception.NewExternalAssetOwnerInitiateTransferException(
			fmt.Sprintf("This loan cannot be bought back, settlement date is earlier than effective transfer settlement date: %s",
				effectiveTransfers[0].SettlementDate()))
	}

	return effectiveTransfers[0], nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) fetchAndValidateEffectiveTransferForCancel(transferID int64) (*investordomain.ExternalAssetOwnerTransfer, error) {
	selectedTransfer, err := s.externalAssetOwnerTransferRepository.FindByID(transferID)
	if err != nil {
		return nil, err
	}
	if selectedTransfer == nil {
		return nil, investorexception.NewExternalAssetOwnerInitiateTransferException(
			fmt.Sprintf("This loan cannot be cancelled, transfer with id %s does not exist", strconv.FormatInt(transferID, 10)))
	}

	effective, err := s.externalAssetOwnerTransferRepository.FindEffectiveTransfersOrderByIDDesc(
		selectedTransfer.LoanID(), service.GetBusinessLocalDate())
	if err != nil {
		return nil, err
	}
	if len(effective) == 0 {
		return nil, investorexception.NewExternalAssetOwnerInitiateTransferException(
			"This loan cannot be cancelled, there is no effective transfer for this loan")
	} else if effective[0].ID() != selectedTransfer.ID() {
		return nil, investorexception.NewExternalAssetOwnerInitiateTransferException(
			"This loan cannot be cancelled, selected transfer is not the latest")
	} else if selectedTransfer.Status() != investordata.ExternalTransferStatusPending &&
		selectedTransfer.Status() != investordata.ExternalTransferStatusBuyback {
		return nil, investorexception.NewExternalAssetOwnerInitiateTransferException(
			"This loan cannot be cancelled, the selected transfer status is not pending or buyback")
	}
	return selectedTransfer, nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) createBuybackTransfer(effectiveTransfer *investordomain.ExternalAssetOwnerTransfer, settlementDate time.Time, externalID *coredomain.ExternalID) *investordomain.ExternalAssetOwnerTransfer {
	effectiveDateFrom := service.GetBusinessLocalDate()

	externalAssetOwnerTransfer := &investordomain.ExternalAssetOwnerTransfer{}
	externalAssetOwnerTransfer.SetExternalID(externalID)
	externalAssetOwnerTransfer.SetOwner(effectiveTransfer.Owner())
	status, err := determineStatusAfterBuyback(effectiveTransfer)
	if err == nil {
		externalAssetOwnerTransfer.SetStatus(status)
	}
	externalAssetOwnerTransfer.SetLoanID(effectiveTransfer.LoanID())
	externalAssetOwnerTransfer.SetExternalLoanID(effectiveTransfer.ExternalLoanID())
	externalAssetOwnerTransfer.SetSettlementDate(settlementDate)
	externalAssetOwnerTransfer.SetEffectiveDateFrom(effectiveDateFrom)
	externalAssetOwnerTransfer.SetEffectiveDateTo(futureDate99991231)
	externalAssetOwnerTransfer.SetPurchasePriceRatio(effectiveTransfer.PurchasePriceRatio())
	externalAssetOwnerTransfer.SetPreviousOwner(effectiveTransfer.Owner())
	return externalAssetOwnerTransfer
}

func determineStatusAfterBuyback(effectiveTransfer *investordomain.ExternalAssetOwnerTransfer) (investordata.ExternalTransferStatus, error) {
	switch effectiveTransfer.Status() {
	case investordata.ExternalTransferStatusPending, investordata.ExternalTransferStatusActive:
		return investordata.ExternalTransferStatusBuyback, nil
	case investordata.ExternalTransferStatusActiveIntermediate:
		return investordata.ExternalTransferStatusBuybackIntermediate, nil
	default:
		return investordata.ExternalTransferStatus{}, investorexception.NewExternalAssetOwnerInitiateTransferException(
			fmt.Sprintf("This loan cannot be bought back, effective transfer is not in right state: %s", effectiveTransfer.Status()))
	}
}

func createCancelTransfer(effectiveTransfer *investordomain.ExternalAssetOwnerTransfer) *investordomain.ExternalAssetOwnerTransfer {
	externalAssetOwnerTransfer := &investordomain.ExternalAssetOwnerTransfer{}
	externalAssetOwnerTransfer.SetExternalID(effectiveTransfer.ExternalID())
	externalAssetOwnerTransfer.SetStatus(investordata.ExternalTransferStatusCancelled)
	externalAssetOwnerTransfer.SetSubStatus(&investordata.ExternalTransferSubStatusUserRequested)
	externalAssetOwnerTransfer.SetLoanID(effectiveTransfer.LoanID())
	externalAssetOwnerTransfer.SetExternalLoanID(effectiveTransfer.ExternalLoanID())
	externalAssetOwnerTransfer.SetExternalGroupID(effectiveTransfer.ExternalGroupID())
	externalAssetOwnerTransfer.SetOwner(effectiveTransfer.Owner())
	externalAssetOwnerTransfer.SetSettlementDate(effectiveTransfer.SettlementDate())
	externalAssetOwnerTransfer.SetEffectiveDateFrom(effectiveTransfer.EffectiveDateFrom())
	externalAssetOwnerTransfer.SetEffectiveDateTo(effectiveTransfer.EffectiveDateTo())
	externalAssetOwnerTransfer.SetPurchasePriceRatio(effectiveTransfer.PurchasePriceRatio())
	return externalAssetOwnerTransfer
}

func (s *ExternalAssetOwnersWriteServiceImpl) buildResponseData(savedExternalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) *data.CommandProcessingResult {
	var externalLoanID *coredomain.ExternalID
	if savedExternalAssetOwnerTransfer.ExternalLoanID() != nil {
		externalLoanID = savedExternalAssetOwnerTransfer.ExternalLoanID()
	}
	return data.NewCommandProcessingResultBuilder().
		WithEntityID(savedExternalAssetOwnerTransfer.ID()).
		WithEntityExternalID(savedExternalAssetOwnerTransfer.ExternalID()).
		WithSubEntityID(savedExternalAssetOwnerTransfer.LoanID()).
		WithSubEntityExternalID(externalLoanID).
		Build()
}

func (s *ExternalAssetOwnersWriteServiceImpl) validateSale(externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer, isDelayedSettlementEnabled bool) error {
	if err := s.validateSettlementDate(externalAssetOwnerTransfer.SettlementDate()); err != nil {
		return err
	}

	effectiveTransfers, err := s.externalAssetOwnerTransferRepository.FindEffectiveTransfersOrderByIDDesc(
		externalAssetOwnerTransfer.LoanID(), service.GetBusinessLocalDate())
	if err != nil {
		return err
	}

	if isDelayedSettlementEnabled {
		return s.validateEffectiveTransferForDelayedSettlementSale(effectiveTransfers)
	}
	return s.validateEffectiveTransferForSale(effectiveTransfers)
}

func (s *ExternalAssetOwnersWriteServiceImpl) validateIntermediarySale(externalAssetOwnerTransfer *investordomain.ExternalAssetOwnerTransfer) error {
	if err := s.validateSettlementDate(externalAssetOwnerTransfer.SettlementDate()); err != nil {
		return err
	}
	return s.validateEffectiveTransferForIntermediarySale(externalAssetOwnerTransfer)
}

func (s *ExternalAssetOwnersWriteServiceImpl) validateSettlementDate(settlementDate time.Time) error {
	if service.IsBeforeBusinessDate(settlementDate) {
		return investorexception.NewExternalAssetOwnerInitiateTransferException("Settlement date cannot be in the past")
	}
	return nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) validateLoanStatus(loanDataForExternalTransfer *cobdata.LoanDataForExternalTransfer, isDelayedSettlementEnabled bool) error {
	loanStatus := loanDataForExternalTransfer.LoanStatus()
	if !containsLoanStatus(s.getValidLoanStatusList(isDelayedSettlementEnabled), loanStatus) {
		return investorexception.NewExternalAssetOwnerInitiateTransferException(
			fmt.Sprintf("Loan status %s is not valid for transfer.", loanStatus))
	}
	return nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) validateLoanStatusIntermediarySale(loanDataForExternalTransfer *cobdata.LoanDataForExternalTransfer) error {
	loanStatus := loanDataForExternalTransfer.LoanStatus()
	if !containsLoanStatus(s.getAllowedLoanStatuses(), loanStatus) {
		return investorexception.NewExternalAssetOwnerInitiateTransferException(
			fmt.Sprintf("Loan status %s is not valid for transfer.", loanStatus))
	}
	return nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) getValidLoanStatusList(isDelayedSettlementEnabled bool) []loandomain.LoanStatus {
	if isDelayedSettlementEnabled {
		return s.getAllowedLoanStatusesForDelayedSettlement()
	}
	return s.getAllowedLoanStatuses()
}

func (s *ExternalAssetOwnersWriteServiceImpl) createSaleTransfer(loanID int64, json *serialization.JsonElement, externalLoanID *coredomain.ExternalID) (*investordomain.ExternalAssetOwnerTransfer, error) {
	externalAssetOwnerTransfer := &investordomain.ExternalAssetOwnerTransfer{}
	effectiveFrom := service.GetBusinessDate()

	owner, err := s.getOwner(json)
	if err != nil {
		return nil, err
	}
	externalAssetOwnerTransfer.SetOwner(owner)
	externalID, err := s.getTransferExternalIDFromJSON(json)
	if err != nil {
		return nil, err
	}
	externalAssetOwnerTransfer.SetExternalID(externalID)
	externalAssetOwnerTransfer.SetStatus(investordata.ExternalTransferStatusPending)
	externalAssetOwnerTransfer.SetPurchasePriceRatio(s.getPurchasePriceRatioFromJSON(json))
	settlementDate, err := s.getSettlementDateFromJSON(json)
	if err != nil {
		return nil, err
	}
	externalAssetOwnerTransfer.SetSettlementDate(settlementDate)
	externalAssetOwnerTransfer.SetEffectiveDateFrom(effectiveFrom)
	externalAssetOwnerTransfer.SetEffectiveDateTo(futureDate99991231)
	externalAssetOwnerTransfer.SetLoanID(loanID)
	externalAssetOwnerTransfer.SetExternalLoanID(externalLoanID)
	groupID, err := s.getTransferExternalGroupIDFromJSON(json)
	if err != nil {
		return nil, err
	}
	externalAssetOwnerTransfer.SetExternalGroupID(groupID)

	previousOwner, err := s.findPreviousAssetOwner(loanID)
	if err != nil {
		return nil, err
	}
	if previousOwner != nil {
		externalAssetOwnerTransfer.SetPreviousOwner(previousOwner)
	}

	return externalAssetOwnerTransfer, nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) createIntermediarySaleTransfer(loanID int64, json *serialization.JsonElement, externalLoanID *coredomain.ExternalID) (*investordomain.ExternalAssetOwnerTransfer, error) {
	externalAssetOwnerTransfer := &investordomain.ExternalAssetOwnerTransfer{}
	effectiveFrom := service.GetBusinessDate()

	owner, err := s.getOwner(json)
	if err != nil {
		return nil, err
	}
	externalAssetOwnerTransfer.SetOwner(owner)
	externalID, err := s.getTransferExternalIDFromJSON(json)
	if err != nil {
		return nil, err
	}
	externalAssetOwnerTransfer.SetExternalID(externalID)
	externalAssetOwnerTransfer.SetStatus(investordata.ExternalTransferStatusPendingIntermediate)
	externalAssetOwnerTransfer.SetPurchasePriceRatio(s.getPurchasePriceRatioFromJSON(json))
	settlementDate, err := s.getSettlementDateFromJSON(json)
	if err != nil {
		return nil, err
	}
	externalAssetOwnerTransfer.SetSettlementDate(settlementDate)
	externalAssetOwnerTransfer.SetEffectiveDateFrom(effectiveFrom)
	externalAssetOwnerTransfer.SetEffectiveDateTo(futureDate99991231)
	externalAssetOwnerTransfer.SetLoanID(loanID)
	externalAssetOwnerTransfer.SetExternalLoanID(externalLoanID)
	groupID, err := s.getTransferExternalGroupIDFromJSON(json)
	if err != nil {
		return nil, err
	}
	externalAssetOwnerTransfer.SetExternalGroupID(groupID)

	previousOwner, err := s.findPreviousAssetOwner(loanID)
	if err != nil {
		return nil, err
	}
	if previousOwner != nil {
		externalAssetOwnerTransfer.SetPreviousOwner(previousOwner)
	}

	return externalAssetOwnerTransfer, nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) findPreviousAssetOwner(loanID int64) (*investordomain.ExternalAssetOwner, error) {
	activeTransfer, err := s.externalAssetOwnersReadService.RetrieveActiveTransferData(&loanID, "", "")
	if err != nil {
		return nil, err
	}
	if activeTransfer != nil && activeTransfer.Owner != nil {
		activeOwnerExternalID := activeTransfer.Owner.ExternalID
		return s.externalAssetOwnerRepository.FindByExternalID(service.ProduceExternalID(activeOwnerExternalID))
	}
	return nil, nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) validateSaleRequestBody(apiRequestBodyAsJSON string) error {
	requestParameters := map[string]struct{}{
		investordata.SettlementDate:          {},
		investordata.OwnerExternalID:         {},
		investordata.TransferExternalID:      {},
		investordata.TransferExternalGroupID: {},
		investordata.PurchasePriceRatio:      {},
		investordata.DateFormat:              {},
		investordata.Locale:                  {},
	}
	var typeOfMap map[string]interface{}
	if err := s.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, apiRequestBodyAsJSON, requestParameters); err != nil {
		return err
	}

	var dataValidationErrors []*data.APIParameterError
	baseDataValidator := data.NewDataValidatorBuilder(&dataValidationErrors).Resource("loantransfer")
	json, err := s.fromAPIJSONHelper.Parse(apiRequestBodyAsJSON)
	if err != nil {
		return err
	}

	ownerExternalID := s.fromAPIJSONHelper.ExtractStringNamed(investordata.OwnerExternalID, json)
	baseDataValidator.Reset().Parameter(investordata.OwnerExternalID).Value(ownerExternalID).NotBlank().
		NotExceedingLengthOf(100)

	transferExternalID := s.fromAPIJSONHelper.ExtractStringNamed(investordata.TransferExternalID, json)
	baseDataValidator.Reset().Parameter(investordata.TransferExternalID).Value(transferExternalID).IgnoreIfNull().
		NotExceedingLengthOf(100)

	purchasePriceRatio := s.fromAPIJSONHelper.ExtractStringNamed(investordata.PurchasePriceRatio, json)
	baseDataValidator.Reset().Parameter(investordata.PurchasePriceRatio).Value(purchasePriceRatio).NotBlank().
		NotExceedingLengthOf(50)

	settlementDate := s.fromAPIJSONHelper.ExtractLocalDateNamed(investordata.SettlementDate, json)
	baseDataValidator.Reset().Parameter(investordata.SettlementDate).Value(settlementDate).NotNull()

	transferExternalGroupID := s.fromAPIJSONHelper.ExtractStringNamed(investordata.TransferExternalGroupID, json)
	baseDataValidator.Reset().Parameter(investordata.TransferExternalGroupID).Value(transferExternalGroupID).
		IgnoreIfNull().NotExceedingLengthOf(100)

	if len(dataValidationErrors) > 0 {
		return exception.NewPlatformAPIDataValidationException(
			"validation.msg.validation.errors.exist", "Validation errors exist.", dataValidationErrors)
	}
	return nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) validateIntermediarySaleRequestBody(apiRequestBodyAsJSON string) error {
	// Same as validateSaleRequestBody (identical parameters and rules in the Java code)
	return s.validateSaleRequestBody(apiRequestBodyAsJSON)
}

func (s *ExternalAssetOwnersWriteServiceImpl) validateBuybackRequestBody(apiRequestBodyAsJSON string) error {
	requestParameters := map[string]struct{}{
		investordata.SettlementDate:     {},
		investordata.TransferExternalID: {},
		investordata.DateFormat:         {},
		investordata.Locale:             {},
	}
	var typeOfMap map[string]interface{}
	if err := s.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, apiRequestBodyAsJSON, requestParameters); err != nil {
		return err
	}

	var dataValidationErrors []*data.APIParameterError
	baseDataValidator := data.NewDataValidatorBuilder(&dataValidationErrors).Resource("loantransfer")
	json, err := s.fromAPIJSONHelper.Parse(apiRequestBodyAsJSON)
	if err != nil {
		return err
	}

	transferExternalID := s.fromAPIJSONHelper.ExtractStringNamed(investordata.TransferExternalID, json)
	baseDataValidator.Reset().Parameter(investordata.TransferExternalID).Value(transferExternalID).IgnoreIfNull().
		NotExceedingLengthOf(100)

	settlementDate := s.fromAPIJSONHelper.ExtractLocalDateNamed(investordata.SettlementDate, json)
	baseDataValidator.Reset().Parameter(investordata.SettlementDate).Value(settlementDate).NotNull()

	if len(dataValidationErrors) > 0 {
		return exception.NewPlatformAPIDataValidationException(
			"validation.msg.validation.errors.exist", "Validation errors exist.", dataValidationErrors)
	}
	return nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) getSettlementDateFromJSON(json *serialization.JsonElement) (time.Time, error) {
	dateFormat := s.fromAPIJSONHelper.ExtractStringNamed(investordata.DateFormat, json)
	locale := s.fromAPIJSONHelper.ExtractStringNamed(investordata.Locale, json)
	return s.fromAPIJSONHelper.ExtractLocalDateNamedWithFormat(investordata.SettlementDate, json, dateFormat,
		serialization.LocaleFromString(locale))
}

func (s *ExternalAssetOwnersWriteServiceImpl) getTransferExternalIDFromJSON(json *serialization.JsonElement) (*coredomain.ExternalID, error) {
	transferExternalID := s.fromAPIJSONHelper.ExtractStringNamed(investordata.TransferExternalID, json)
	if transferExternalID == "" {
		return coredomain.GenerateExternalID(), nil
	}
	return service.ProduceExternalID(transferExternalID), nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) getTransferExternalGroupIDFromJSON(json *serialization.JsonElement) (*coredomain.ExternalID, error) {
	transferExternalGroupID := s.fromAPIJSONHelper.ExtractStringNamed(investordata.TransferExternalGroupID, json)
	if transferExternalGroupID == "" {
		return nil, nil
	}
	return service.ProduceExternalID(transferExternalGroupID), nil
}

func (s *ExternalAssetOwnersWriteServiceImpl) getPurchasePriceRatioFromJSON(json *serialization.JsonElement) string {
	return s.fromAPIJSONHelper.ExtractStringNamed(investordata.PurchasePriceRatio, json)
}

func (s *ExternalAssetOwnersWriteServiceImpl) getOwner(json *serialization.JsonElement) (*investordomain.ExternalAssetOwner, error) {
	ownerExternalID := s.fromAPIJSONHelper.ExtractStringNamed(investordata.OwnerExternalID, json)
	externalID := service.ProduceExternalID(ownerExternalID)
	owner, err := s.externalAssetOwnerRepository.FindByExternalID(externalID)
	if err != nil {
		return nil, err
	}
	if owner != nil {
		return owner, nil
	}
	ownerID, err := s.findOrCreateOwnerID(externalID)
	if err != nil {
		return nil, err
	}
	// getReferenceById returns a lazy proxy without hitting the DB. findById would fail
	// here because the outer transaction's persistence context does not contain the entity
	// committed by the inner REQUIRES_NEW transaction.
	return s.externalAssetOwnerRepository.GetReferenceByID(ownerID)
}

func (s *ExternalAssetOwnersWriteServiceImpl) findOrCreateOwnerID(externalID *coredomain.ExternalID) (int64, error) {
	id, err := s.externalAssetOwnerHelper.FindOrCreateID(externalID)
	if err != nil {
		// Another thread may have created the owner concurrently - retry
		// (Java checks for a constraint violation via SQLState; in Go, adapt to your DB driver's error type)
		id, err = s.externalAssetOwnerHelper.FindOrCreateID(externalID)
		if err != nil {
			return 0, err
		}
	}
	return id, nil
}

func createAndGetAssetOwner(externalID string, repository investordomain.ExternalAssetOwnerRepository) (*investordomain.ExternalAssetOwner, error) {
	externalAssetOwner := &investordomain.ExternalAssetOwner{}
	externalAssetOwner.SetExternalID(service.ProduceExternalID(externalID))
	return repository.SaveAndFlush(externalAssetOwner)
}

func (s *ExternalAssetOwnersWriteServiceImpl) getAllowedLoanStatuses() []loandomain.LoanStatus {
	return s.configurationDomainService.GetAllowedLoanStatusesForExternalAssetTransfer()
}

func (s *ExternalAssetOwnersWriteServiceImpl) getAllowedLoanStatusesForDelayedSettlement() []loandomain.LoanStatus {
	return s.configurationDomainService.GetAllowedLoanStatusesOfDelayedSettlementForExternalAssetTransfer()
}

func (s *ExternalAssetOwnersWriteServiceImpl) CreateExternalAssetOwner(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	if err := s.externalAssetOwnerValidator.ValidateForCreate(command); err != nil {
		return nil, err
	}
	ownerExternalID := command.StringValueOfParameterNamed(investordata.OwnerExternalID)
	existing, err := s.externalAssetOwnerRepository.FindByExternalID(service.ProduceExternalID(ownerExternalID))
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, investorexception.NewExternalAssetOwnerDuplicateException(ownerExternalID)
	}

	externalAssetOwner, err := createAndGetAssetOwner(ownerExternalID, s.externalAssetOwnerRepository)
	if err != nil {
		return nil, err
	}
	return data.NewCommandProcessingResultBuilder().WithEntityID(externalAssetOwner.ID).Build(), nil
}

// helper functions

func containsExternalTransferStatus(statuses []investordata.ExternalTransferStatus, status investordata.ExternalTransferStatus) bool {
	for _, s := range statuses {
		if s == status {
			return true
		}
	}
	return false
}

func statusSetEquals(set map[investordata.ExternalTransferStatus]struct{}, expected ...investordata.ExternalTransferStatus) bool {
	if len(set) != len(expected) {
		return false
	}
	for _, e := range expected {
		if _, ok := set[e]; !ok {
			return false
		}
	}
	return true
}

func containsLoanStatus(statuses []loandomain.LoanStatus, status loandomain.LoanStatus) bool {
	for _, s := range statuses {
		if s == status {
			return true
		}
	}
	return false
}
