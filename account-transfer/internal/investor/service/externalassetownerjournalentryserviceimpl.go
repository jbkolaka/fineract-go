package service

import (
	"errors"
	"log"

	journalentrydomain "github.com/jbkolaka/fineract-go/accounting/internal/accounting/journalentry/domain"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/infrastructure/event/business/domain/journalentry"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	loandomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanaccount/domain"
)

// ExternalAssetOwnerJournalEntryServiceImpl implements
// ExternalAssetOwnerJournalEntryService.
type ExternalAssetOwnerJournalEntryServiceImpl struct {
	businessEventNotifierService                    eventservice.BusinessEventNotifierService
	externalAssetOwnerJournalEntryMappingRepository investordomain.ExternalAssetOwnerJournalEntryMappingRepository
	externalAssetOwnerTransferLoanMappingRepository investordomain.ExternalAssetOwnerTransferLoanMappingRepository
	loanTransactionRepository                       loandomain.LoanTransactionRepository
	excludedTransactionTypesService                 ExcludedTransactionTypesService
}

func NewExternalAssetOwnerJournalEntryServiceImpl(
	businessEventNotifierService eventservice.BusinessEventNotifierService,
	externalAssetOwnerJournalEntryMappingRepository investordomain.ExternalAssetOwnerJournalEntryMappingRepository,
	externalAssetOwnerTransferLoanMappingRepository investordomain.ExternalAssetOwnerTransferLoanMappingRepository,
	loanTransactionRepository loandomain.LoanTransactionRepository,
	excludedTransactionTypesService ExcludedTransactionTypesService,
) *ExternalAssetOwnerJournalEntryServiceImpl {
	return &ExternalAssetOwnerJournalEntryServiceImpl{
		businessEventNotifierService:                    businessEventNotifierService,
		externalAssetOwnerJournalEntryMappingRepository: externalAssetOwnerJournalEntryMappingRepository,
		externalAssetOwnerTransferLoanMappingRepository: externalAssetOwnerTransferLoanMappingRepository,
		loanTransactionRepository:                       loanTransactionRepository,
		excludedTransactionTypesService:                 excludedTransactionTypesService,
	}
}

// AddListeners registers the post-business-event listener for journal entry
// creation. In Java this is annotated with @PostConstruct; in Go call it
// explicitly during application startup.
func (s *ExternalAssetOwnerJournalEntryServiceImpl) AddListeners() {
	s.businessEventNotifierService.AddPostBusinessEventListener(
		journalentry.NewLoanJournalEntryCreatedBusinessEventType(),
		func(event *journalentry.LoanJournalEntryCreatedBusinessEvent) {
			s.handleJournalEntryCreated(event.JournalEntry())
		},
	)
}

// handleJournalEntryCreated is package-private for testing purposes.
func (s *ExternalAssetOwnerJournalEntryServiceImpl) handleJournalEntryCreated(journalEntry *journalentrydomain.JournalEntry) error {
	taggingData, err := s.loanTransactionRepository.FindOwnerTaggingDataByID(journalEntry.LoanTransactionID())
	if err != nil {
		return err
	}
	if taggingData == nil {
		return errors.New("loan transaction owner tagging data not found")
	}

	transferLoanMapping, err := s.externalAssetOwnerTransferLoanMappingRepository.FindByLoanID(taggingData.LoanID())
	if err != nil {
		return err
	}
	if transferLoanMapping != nil {
		return s.attributeToOwner(journalEntry, taggingData, transferLoanMapping)
	}
	return nil
}

func (s *ExternalAssetOwnerJournalEntryServiceImpl) attributeToOwner(journalEntry *journalentrydomain.JournalEntry, taggingData *loandomain.LoanTransactionOwnerTaggingData, transferLoanMapping *investordomain.ExternalAssetOwnerTransferLoanMapping) error {
	excluded, err := s.excludedTransactionTypesService.IsExcluded(taggingData.LoanID(), taggingData.LoanProductID(), taggingData.TransactionType())
	if err != nil {
		return err
	}
	if excluded {
		log.Printf("debug: Skipping external asset owner attribution of journal entry of loan transaction %d: transaction type %s is excluded for loan %d",
			journalEntry.LoanTransactionID(), taggingData.TransactionType(), taggingData.LoanID())
		return nil
	}

	mapping := &investordomain.ExternalAssetOwnerJournalEntryMapping{}
	mapping.SetJournalEntry(journalEntry)
	mapping.SetOwner(transferLoanMapping.OwnerTransfer().Owner())
	_, err = s.externalAssetOwnerJournalEntryMappingRepository.SaveAndFlush(mapping)
	return err
}
