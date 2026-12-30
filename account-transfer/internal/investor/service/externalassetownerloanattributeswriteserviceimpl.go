package service

import (
	"log"
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data/attribute"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	investorexception "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/exception"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/serialization"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/service"
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
)

// ExternalAssetOwnerLoanAttributesWriteServiceImpl implements
// ExternalAssetOwnerLoanAttributesWriteService.
type ExternalAssetOwnerLoanAttributesWriteServiceImpl struct {
	snapshotRepository                   investordomain.ExternalAssetOwnerLoanAttributeSnapshotRepository
	loanProductAttributesReadService     ExternalAssetOwnerLoanProductAttributesReadService
	externalAssetOwnerTransferRepository investordomain.ExternalAssetOwnerTransferRepository
	attributeValidator                   *serialization.ExternalAssetOwnerAttributeValidator
	loanRepository                       loandomain.LoanRepository
	delayedSettlementAttributeService    DelayedSettlementAttributeService
}

// transfers whose execution depends on the settlement model they were initiated under
var settlementModelBoundTransferStatuses = []investordata.ExternalTransferStatus{
	investordata.ExternalTransferStatusPending,
	investordata.ExternalTransferStatusPendingIntermediate,
	investordata.ExternalTransferStatusActiveIntermediate,
	investordata.ExternalTransferStatusBuybackIntermediate,
}

func NewExternalAssetOwnerLoanAttributesWriteServiceImpl(
	snapshotRepository investordomain.ExternalAssetOwnerLoanAttributeSnapshotRepository,
	loanProductAttributesReadService ExternalAssetOwnerLoanProductAttributesReadService,
	externalAssetOwnerTransferRepository investordomain.ExternalAssetOwnerTransferRepository,
	attributeValidator *serialization.ExternalAssetOwnerAttributeValidator,
	loanRepository loandomain.LoanRepository,
	delayedSettlementAttributeService DelayedSettlementAttributeService,
) *ExternalAssetOwnerLoanAttributesWriteServiceImpl {
	return &ExternalAssetOwnerLoanAttributesWriteServiceImpl{
		snapshotRepository:                   snapshotRepository,
		loanProductAttributesReadService:     loanProductAttributesReadService,
		externalAssetOwnerTransferRepository: externalAssetOwnerTransferRepository,
		attributeValidator:                   attributeValidator,
		loanRepository:                       loanRepository,
		delayedSettlementAttributeService:    delayedSettlementAttributeService,
	}
}

var _ ExternalAssetOwnerLoanAttributesWriteService = (*ExternalAssetOwnerLoanAttributesWriteServiceImpl)(nil)

func (s *ExternalAssetOwnerLoanAttributesWriteServiceImpl) CopyLoanProductAttributesIfAbsent(loan *loandomain.Loan, saleTransfer *investordomain.ExternalAssetOwnerTransfer) error {
	exists, err := s.snapshotRepository.ExistsByLoanID(loan.ID())
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	snapshot := investordomain.NewExternalAssetOwnerLoanAttributeSnapshot(loan.ID(), saleTransfer.ID())
	firstValuePerKey, err := s.firstValuePerKey(loan.ProductID())
	if err != nil {
		return err
	}
	for k, v := range firstValuePerKey {
		snapshot.PutAttribute(k, v)
	}
	if err := s.alignSettlementModelWithExecutedSale(loan.ID(), snapshot, saleTransfer); err != nil {
		return err
	}
	if _, err := s.snapshotRepository.SaveAndFlush(snapshot); err != nil {
		return err
	}
	log.Printf("debug: Copied %d external asset owner loan product attributes of loan product %d to loan %d on transfer %d",
		len(snapshot.Attributes()), loan.ProductID(), loan.ID(), saleTransfer.ID())
	return nil
}

// alignSettlementModelWithExecutedSale: The settlement model of a sale is
// decided when the sale is initiated, but the copy is taken when COB executes
// it. If the product's SETTLEMENT_MODEL changed in between, copying the product
// value would freeze a settlement model that contradicts the transfers of the
// loan, and no later sale or buyback of the loan would pass validation. The
// copy therefore records the settlement model the executed sale was initiated
// under.
func (s *ExternalAssetOwnerLoanAttributesWriteServiceImpl) alignSettlementModelWithExecutedSale(loanID int64, snapshot *investordomain.ExternalAssetOwnerLoanAttributeSnapshot, saleTransfer *investordomain.ExternalAssetOwnerTransfer) error {
	settlementModelKey := attribute.SettlementModelDelayedSettlement.AttributeKey()
	var copiedValue *string
	for _, attr := range snapshot.Attributes() {
		if attr.AttributeKey() == settlementModelKey {
			v := attr.AttributeValue()
			copiedValue = &v
			break
		}
	}
	copiedAsDelayed := copiedValue != nil && strings.EqualFold(attribute.SettlementModelDelayedSettlement.AttributeValue(), *copiedValue)
	executedAsDelayed, err := s.delayedSettlementAttributeService.IsSaleUnderDelayedSettlement(saleTransfer)
	if err != nil {
		return err
	}
	if copiedAsDelayed == executedAsDelayed {
		return nil
	}
	var settlementModel string
	if executedAsDelayed {
		settlementModel = attribute.SettlementModelDelayedSettlement.AttributeValue()
	} else {
		settlementModel = attribute.SettlementModelDefaultSettlement.AttributeValue()
	}
	log.Printf("warn: Loan %d: the loan product SETTLEMENT_MODEL is %v but transfer %d was initiated under %s; the loan-level copy keeps %s",
		loanID, copiedValue, saleTransfer.ID(), settlementModel, settlementModel)
	snapshot.PutAttribute(settlementModelKey, settlementModel)
	return nil
}

func (s *ExternalAssetOwnerLoanAttributesWriteServiceImpl) UpdateLoanAttribute(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	loanID := command.LoanID()
	attributeKey := command.StringValueOfParameterNamedAllowingNull(investordata.AttributeKey)
	attributeValue := command.StringValueOfParameterNamedAllowingNull(investordata.AttributeValue)
	if err := s.attributeValidator.ValidateRequest(command.JSON(), attributeKey, attributeValue); err != nil {
		return nil, err
	}
	normalizedAttributeValue, err := s.attributeValidator.ValidateAndNormalize(attributeKey, attributeValue)
	if err != nil {
		return nil, err
	}
	snapshot, err := s.snapshotRepository.FindByLoanIDForUpdate(loanID)
	if err != nil {
		return nil, err
	}
	if snapshot == nil {
		return nil, s.noLoanLevelCopyOrLoanNotFound(loanID)
	}
	if attribute.SettlementModelDelayedSettlement.AttributeKey() == attributeKey {
		inProgress, err := s.isSettlementModelBoundTransferInProgress(loanID)
		if err != nil {
			return nil, err
		}
		if inProgress {
			return nil, investorexception.NewExternalAssetOwnerLoanAttributeSettlementModelTransferInProgressException(loanID)
		}
	}
	snapshot.PutAttribute(attributeKey, normalizedAttributeValue)
	if _, err := s.snapshotRepository.SaveAndFlush(snapshot); err != nil {
		return nil, err
	}
	return data.NewCommandProcessingResultBuilder().WithEntityID(loanID).WithLoanID(loanID).Build(), nil
}

func (s *ExternalAssetOwnerLoanAttributesWriteServiceImpl) LockLoanLevelCopy(loanID int64) error {
	_, err := s.snapshotRepository.FindByLoanIDForUpdate(loanID)
	return err
}

func (s *ExternalAssetOwnerLoanAttributesWriteServiceImpl) noLoanLevelCopyOrLoanNotFound(loanID int64) error {
	exists, err := s.loanRepository.ExistsByID(loanID)
	if err != nil {
		return err
	}
	if !exists {
		return loandomexception.NewLoanNotFoundException(loanID)
	}
	return investorexception.NewExternalAssetOwnerLoanAttributeNoLoanLevelCopyException(loanID)
}

func (s *ExternalAssetOwnerLoanAttributesWriteServiceImpl) firstValuePerKey(loanProductID int64) (map[string]string, error) {
	attributes := make(map[string]string)
	page, err := s.loanProductAttributesReadService.RetrieveAllLoanProductAttributesByLoanProductID(loanProductID, "")
	if err != nil {
		return nil, err
	}
	for _, attr := range page.PageItems() {
		if _, exists := attributes[attr.AttributeKey]; !exists {
			attributes[attr.AttributeKey] = attr.AttributeValue
		}
	}
	return attributes, nil
}

func (s *ExternalAssetOwnerLoanAttributesWriteServiceImpl) isSettlementModelBoundTransferInProgress(loanID int64) (bool, error) {
	transfers, err := s.externalAssetOwnerTransferRepository.FindAllForUpdateByLoanIDAndStatusInAndEffectiveDateTo(
		loanID, settlementModelBoundTransferStatuses, service.FutureDate99991231)
	if err != nil {
		return false, err
	}
	return len(transfers) > 0, nil
}
