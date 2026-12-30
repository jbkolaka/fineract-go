package investor

import (
	"errors"
	"reflect"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/infrastructure/event/business/domain"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/infrastructure/event/external/service/serialization/serializer"
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	investorservice "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/service"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/organisation/monetary/domain"
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
	"github.com/shopspring/decimal"
)

// InvestorBusinessEventSerializer serializes InvestorBusinessEvent instances to
// LoanOwnershipTransferDataV1 Avro DTOs.
type InvestorBusinessEventSerializer struct {
	*serializer.AbstractBusinessEventWithCustomDataSerializer[investordomain.InvestorBusinessEvent]

	externalAssetOwnersReadService     investorservice.ExternalAssetOwnersReadService
	externalEventCustomDataSerializers []serializer.ExternalEventCustomDataSerializer[investordomain.InvestorBusinessEvent]
}

var executedTransferStatuses = map[investordata.ExternalTransferStatus]struct{}{
	investordata.ExternalTransferStatusActive:              {},
	investordata.ExternalTransferStatusActiveIntermediate:  {},
	investordata.ExternalTransferStatusBuyback:             {},
	investordata.ExternalTransferStatusBuybackIntermediate: {},
}

func NewInvestorBusinessEventSerializer(
	externalAssetOwnersReadService investorservice.ExternalAssetOwnersReadService,
	externalEventCustomDataSerializers []serializer.ExternalEventCustomDataSerializer[investordomain.InvestorBusinessEvent],
) *InvestorBusinessEventSerializer {
	return &InvestorBusinessEventSerializer{
		externalAssetOwnersReadService:     externalAssetOwnersReadService,
		externalEventCustomDataSerializers: externalEventCustomDataSerializers,
	}
}

func getCurrencyFromEvent(event *investordomain.InvestorBusinessEvent) *avrogeneric.CurrencyDataV1 {
	loanCurrency := event.Loan.Currency()
	return avrogeneric.NewCurrencyDataV1Builder().
		SetCode(loanCurrency.Code()).
		SetDecimalPlaces(loanCurrency.DigitsAfterDecimal()).
		SetInMultiplesOf(loanCurrency.InMultiplesOf()).
		Build()
}

func (s *InvestorBusinessEventSerializer) CanSerialize(event domain.BusinessEvent[interface{}]) bool {
	_, ok := event.(*investordomain.InvestorBusinessEvent)
	return ok
}

func (s *InvestorBusinessEventSerializer) SupportedSchema() reflect.Type {
	return reflect.TypeOf(avroloan.LoanOwnershipTransferDataV1{})
}

func (s *InvestorBusinessEventSerializer) ExternalEventCustomDataSerializers() []serializer.ExternalEventCustomDataSerializer[investordomain.InvestorBusinessEvent] {
	return s.externalEventCustomDataSerializers
}

func (s *InvestorBusinessEventSerializer) ToAvroDTO(rawEvent domain.BusinessEvent[interface{}]) (*avroloan.LoanOwnershipTransferDataV1, error) {
	event, ok := rawEvent.(*investordomain.InvestorBusinessEvent)
	if !ok {
		return nil, errors.New("unexpected event type")
	}

	transferData, err := s.externalAssetOwnersReadService.RetrieveTransferData(event.Value().ID())
	if err != nil {
		return nil, err
	}
	transferType := getType(transferData.Status)
	if investordata.ExternalTransferStatusDeclined == transferData.Status ||
		investordata.ExternalTransferStatusCancelled == transferData.Status {
		originalTransferData, err := s.externalAssetOwnersReadService.RetrieveFirstTransferByExternalID(event.Value().ExternalID())
		if err != nil {
			return nil, err
		}
		transferType = getType(originalTransferData.Status)
	}

	builder := avroloan.NewLoanOwnershipTransferDataV1Builder().
		SetLoanID(transferData.Loan.LoanID).
		SetLoanExternalID(transferData.Loan.ExternalID).
		SetTransferExternalID(transferData.TransferExternalID).
		SetAssetOwnerExternalID(transferData.Owner.ExternalID).
		SetPreviousOwnerExternalID(previousOwnerExternalID(transferData.PreviousOwner)).
		SetTransferExternalGroupID(transferData.TransferExternalGroupID).
		SetPurchasePriceRatio(transferData.PurchasePriceRatio).
		SetCurrency(getCurrencyFromEvent(event)).
		SetSettlementDate(transferData.SettlementDate.Format(service.DefaultDateFormatter)).
		SetSubmittedDate(transferData.SettlementDate.Format(service.DefaultDateFormatter)).
		SetType(transferType).
		SetTransferStatus(getStatus(transferData.Status)).
		SetTransferStatusReason(getTransferStatusReason(transferData.SubStatus)).
		SetCustomData(s.CollectCustomData(event))

	if transferData.Details != nil {
		builder.
			SetTotalOutstandingBalanceAmount(transferData.Details.TotalOutstanding).
			SetOutstandingPrincipalPortion(transferData.Details.TotalPrincipalOutstanding).
			SetOutstandingInterestPortion(transferData.Details.TotalInterestOutstanding).
			SetOutstandingFeePortion(transferData.Details.TotalFeeChargesOutstanding).
			SetOutstandingPenaltyPortion(transferData.Details.TotalPenaltyChargesOutstanding).
			SetUnpaidChargeData(s.getUnpaidChargeData(event)).
			SetOverPaymentPortion(transferData.Details.TotalOverpaid)
	}

	return builder.Build(), nil
}

func getType(transferStatus investordata.ExternalTransferStatus) string {
	if transferStatus == investordata.ExternalTransferStatusBuyback ||
		transferStatus == investordata.ExternalTransferStatusBuybackIntermediate {
		return "BUYBACK"
	}

	if transferStatus == investordata.ExternalTransferStatusActiveIntermediate ||
		transferStatus == investordata.ExternalTransferStatusPendingIntermediate {
		return "INTERMEDIARYSALE"
	}

	return "SALE"
}

func (s *InvestorBusinessEventSerializer) getUnpaidChargeData(event *investordomain.InvestorBusinessEvent) []*avroloan.UnpaidChargeDataV1 {
	mp := make(map[int64]*avroloan.UnpaidChargeDataV1)
	for _, loanCharge := range event.Loan.LoanCharges() {
		addToMap(mp, loanCharge)
	}
	values := make([]*avroloan.UnpaidChargeDataV1, 0, len(mp))
	for _, v := range mp {
		values = append(values, v)
	}
	return values
}

func addToMap(mp map[int64]*avroloan.UnpaidChargeDataV1, loanCharge *loandomain.LoanCharge) {
	if loanCharge.AmountOutstanding().Compare(decimal.Zero) > 0 {
		toAdd := avroloan.NewUnpaidChargeDataV1(
			loanCharge.Charge().ID(),
			loanCharge.Name(),
			loanCharge.AmountOutstanding(),
		)
		unpaidChargeDataV1 := mp[loanCharge.Charge().ID()]
		if unpaidChargeDataV1 == nil {
			mp[toAdd.ChargeID()] = toAdd
		} else {
			unpaidChargeDataV1.SetOutstandingAmount(unpaidChargeDataV1.OutstandingAmount().Add(toAdd.OutstandingAmount()))
		}
	}
}

func getStatus(status investordata.ExternalTransferStatus) string {
	if _, ok := executedTransferStatuses[status]; ok {
		return "EXECUTED"
	}
	if investordata.ExternalTransferStatusDeclined == status ||
		investordata.ExternalTransferStatusCancelled == status {
		return status.Name()
	}
	return "UNKNOWN"
}

func getTransferStatusReason(subStatus *investordata.ExternalTransferSubStatus) *string {
	if subStatus != nil {
		name := subStatus.Name()
		return &name
	}
	return nil
}

func previousOwnerExternalID(previousOwner *investordata.ExternalTransferOwnerData) *string {
	if previousOwner != nil {
		id := previousOwner.ExternalID
		return &id
	}
	return nil
}
