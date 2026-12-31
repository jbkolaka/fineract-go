// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/service/StandingInstructionExecutionService.java
package service

import (
	"time"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/domain"
)

// StandingInstructionExecutionService mirrors
// org.apache.fineract.portfolio.account.service.StandingInstructionExecutionService.
type StandingInstructionExecutionService interface {
	Execute(accountTransferDTO data.AccountTransferDTO, standingInstructionID int64, transactionDate time.Time, transferredAmount float64, status domain.StandingInstructionHistoryStatus) (bool, error)
	RecordFailure(standingInstructionID int64, errorLog string) error
}
