package service

import (
	"errors"

	"github.com/jbkolaka/fineract-go/accounting/internal/accounting/journalentry"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/jpa"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	investorexception "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/exception"
)

// ExternalAssetOwnersReadServiceImpl implements ExternalAssetOwnersReadService.
type ExternalAssetOwnersReadServiceImpl struct {
	externalAssetOwnerTransferRepository                    investordomain.ExternalAssetOwnerTransferRepository
	externalAssetOwnerTransferLoanMappingRepository         investordomain.ExternalAssetOwnerTransferLoanMappingRepository
	externalAssetOwnerTransferJournalEntryMappingRepository investordomain.ExternalAssetOwnerTransferJournalEntryMappingRepository
	externalAssetOwnerJournalEntryMappingRepository         investordomain.ExternalAssetOwnerJournalEntryMappingRepository
	mapper                                                  *ExternalAssetOwnersTransferMapper
	journalEntryMapper                                      journalentry.JournalEntryMapper
	externalAssetOwnerRepository                            investordomain.ExternalAssetOwnerRepository
}

func NewExternalAssetOwnersReadServiceImpl(
	externalAssetOwnerTransferRepository investordomain.ExternalAssetOwnerTransferRepository,
	externalAssetOwnerTransferLoanMappingRepository investordomain.ExternalAssetOwnerTransferLoanMappingRepository,
	externalAssetOwnerTransferJournalEntryMappingRepository investordomain.ExternalAssetOwnerTransferJournalEntryMappingRepository,
	externalAssetOwnerJournalEntryMappingRepository investordomain.ExternalAssetOwnerJournalEntryMappingRepository,
	mapper *ExternalAssetOwnersTransferMapper,
	journalEntryMapper journalentry.JournalEntryMapper,
	externalAssetOwnerRepository investordomain.ExternalAssetOwnerRepository,
) *ExternalAssetOwnersReadServiceImpl {
	return &ExternalAssetOwnersReadServiceImpl{
		externalAssetOwnerTransferRepository:                    externalAssetOwnerTransferRepository,
		externalAssetOwnerTransferLoanMappingRepository:         externalAssetOwnerTransferLoanMappingRepository,
		externalAssetOwnerTransferJournalEntryMappingRepository: externalAssetOwnerTransferJournalEntryMappingRepository,
		externalAssetOwnerJournalEntryMappingRepository:         externalAssetOwnerJournalEntryMappingRepository,
		mapper:                       mapper,
		journalEntryMapper:           journalEntryMapper,
		externalAssetOwnerRepository: externalAssetOwnerRepository,
	}
}

var _ ExternalAssetOwnersReadService = (*ExternalAssetOwnersReadServiceImpl)(nil)

func (s *ExternalAssetOwnersReadServiceImpl) RetrieveTransferData(loanID int64, externalLoanID, externalTransferID string, offset, limit *int) (*service.Page[*investordata.ExternalTransferData], error) {
	var result *service.Page[*investordomain.ExternalAssetOwnerTransfer]
	pageRequest := getPageRequest(offset, limit)
	var err error
	if loanID != 0 {
		result, err = s.externalAssetOwnerTransferRepository.FindAllByLoanID(loanID, pageRequest)
	} else if externalLoanID != "" {
		result, err = s.externalAssetOwnerTransferRepository.FindAllByExternalLoanID(service.ProduceExternalID(externalLoanID), pageRequest)
	} else if externalTransferID != "" {
		result, err = s.externalAssetOwnerTransferRepository.FindAllByExternalID(service.ProduceExternalID(externalTransferID), pageRequest)
	} else {
		return nil, errors.New("At least one of the following parameters must be provided: loanId, externalLoanId, transferExternalId")
	}
	if err != nil {
		return nil, err
	}
	return mapTransferPage(result, s.mapper), nil
}

func (s *ExternalAssetOwnersReadServiceImpl) RetrieveActiveTransferData(loanID *int64, externalLoanID, transferExternalID string) (*investordata.ExternalTransferData, error) {
	var result *investordomain.ExternalAssetOwnerTransferLoanMapping
	var err error
	if loanID != nil {
		result, err = s.externalAssetOwnerTransferLoanMappingRepository.FindByLoanID(*loanID)
	} else if externalLoanID != "" {
		result, err = s.externalAssetOwnerTransferLoanMappingRepository.FindByLoanExternalID(service.ProduceExternalID(externalLoanID))
	} else if transferExternalID != "" {
		result, err = s.externalAssetOwnerTransferLoanMappingRepository.FindByTransferExternalID(service.ProduceExternalID(transferExternalID))
	} else {
		return nil, errors.New("At least one of the following parameters must be provided: loanId, externalLoanId, transferExternalId")
	}
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return s.mapper.MapTransfer(result.OwnerTransfer()), nil
}

func (s *ExternalAssetOwnersReadServiceImpl) RetrieveJournalEntriesOfTransfer(transferID int64, offset, limit *int) (*investordata.ExternalOwnerTransferJournalEntryData, error) {
	pageRequest := getPageRequest(offset, limit)
	result, err := s.externalAssetOwnerTransferJournalEntryMappingRepository.FindByTransferID(transferID, pageRequest)
	if err != nil {
		return nil, err
	}
	mappedResult := &investordata.ExternalOwnerTransferJournalEntryData{}
	if len(result.Content) > 0 {
		mappedResult.JournalEntryData = mapJournalEntries(result, s.journalEntryMapper)
		mappedResult.TransferData = s.mapper.MapTransfer(result.Content[0].OwnerTransfer())
	}
	return mappedResult, nil
}

func (s *ExternalAssetOwnersReadServiceImpl) RetrieveJournalEntriesOfOwner(ownerExternalID string, offset, limit *int) (*investordata.ExternalOwnerJournalEntryData, error) {
	pageRequest := getPageRequest(offset, limit)
	result, err := s.externalAssetOwnerJournalEntryMappingRepository.FindByExternalOwnerID(service.ProduceExternalID(ownerExternalID), pageRequest)
	if err != nil {
		return nil, err
	}
	mappedResult := &investordata.ExternalOwnerJournalEntryData{}
	if len(result.Content) > 0 {
		mappedResult.JournalEntryData = mapJournalEntries(result, s.journalEntryMapper)
		mappedResult.OwnerData = s.mapper.MapOwner(result.Content[0].Owner())
	}
	return mappedResult, nil
}

func (s *ExternalAssetOwnersReadServiceImpl) RetrieveFirstTransferByExternalID(externalTransferID *domain.ExternalID) (*investordata.ExternalTransferData, error) {
	transfers, err := s.externalAssetOwnerTransferRepository.FindByExternalIDOrderByIDAsc(externalTransferID, jpa.NewPageRequest(0, 1, nil))
	if err != nil {
		return nil, err
	}
	if len(transfers) == 0 {
		return nil, investorexception.NewExternalAssetOwnerTransferNotFoundExceptionByExternalID(externalTransferID)
	}
	return s.mapper.MapTransfer(transfers[0]), nil
}

func (s *ExternalAssetOwnersReadServiceImpl) RetrieveLastTransferIDByExternalID(externalTransferID *domain.ExternalID) (int64, error) {
	id, err := s.externalAssetOwnerTransferRepository.FindLastByExternalIDOrderByIDDesc(externalTransferID)
	if err != nil {
		return 0, err
	}
	if id == nil {
		return 0, investorexception.NewExternalAssetOwnerTransferNotFoundExceptionByExternalID(externalTransferID)
	}
	return *id, nil
}

func (s *ExternalAssetOwnersReadServiceImpl) RetrieveTransferDataByID(transferID int64) (*investordata.ExternalTransferData, error) {
	transfer, err := s.externalAssetOwnerTransferRepository.FindByID(transferID)
	if err != nil {
		return nil, err
	}
	if transfer == nil {
		return nil, investorexception.NewExternalAssetOwnerTransferNotFoundExceptionByID(transferID)
	}
	return s.mapper.MapTransfer(transfer), nil
}

func (s *ExternalAssetOwnersReadServiceImpl) RetrieveAllExternalOwners() ([]*investordata.ExternalTransferOwnerData, error) {
	owners, err := s.externalAssetOwnerRepository.FindAll()
	if err != nil {
		return nil, err
	}
	return s.mapper.MapOwners(owners), nil
}

func getPageRequest(offset, limit *int) *jpa.PageRequest {
	o := 0
	if offset != nil {
		o = *offset
	}
	l := service.DefaultPageLimit
	if limit != nil {
		l = *limit
	}
	return jpa.NewPageRequest(o, l, jpa.SortBy("id"))
}
