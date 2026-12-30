package service

import (
	"time"

	configurationdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/domain"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
)

// BackdatedTransactionValidationService enforces the
// disallow-backdated-transactions global configuration (FINERACT-1950).
//
// When the configuration is enabled, portfolio transactions dated more than N
// days before the current business date are rejected, where N is the
// configuration's value (0 or unset allows only current-date transactions).
type BackdatedTransactionValidationService struct {
	configurationDomainService configurationdomain.ConfigurationDomainService
}

func NewBackdatedTransactionValidationService(
	configurationDomainService configurationdomain.ConfigurationDomainService,
) *BackdatedTransactionValidationService {
	return &BackdatedTransactionValidationService{
		configurationDomainService: configurationDomainService,
	}
}

func (s *BackdatedTransactionValidationService) ValidateTransactionDate(transactionDate *time.Time) error {
	if transactionDate == nil || !s.configurationDomainService.IsBackdatedTransactionsDisallowed() {
		return nil
	}
	businessDate := service.GetBusinessLocalDate()
	toleranceDays := s.configurationDomainService.RetrieveBackdatedTransactionsToleranceDays()
	var days int64
	if toleranceDays > 0 {
		days = toleranceDays
	}
	earliestAllowedDate := businessDate.AddDate(0, 0, -int(days))
	if transactionDate.Before(earliestAllowedDate) {
		return coreexception.NewGeneralPlatformDomainRuleException(
			"error.msg.transaction.backdated.not.allowed",
			"Backdated transactions are disallowed",
			transactionDate, earliestAllowedDate,
		)
	}
	return nil
}
