// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/service/StandingInstructionReadService.java
package service

import (
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data"
)

// StandingInstructionReadService mirrors
// org.apache.fineract.portfolio.account.service.StandingInstructionReadService.
type StandingInstructionReadService interface {
	RetrieveTemplate(fromOfficeID, fromClientID, fromAccountID *int64, fromAccountType *int, toOfficeID, toClientID, toAccountID *int64, toAccountType *int, transferType *int) (*data.StandingInstructionData, error)
	RetrieveAll(standingInstructionDTO data.StandingInstructionDTO) (*data.Page[data.StandingInstructionData], error)
	RetrieveOne(instructionID int64) (*data.StandingInstructionData, error)
	RetrieveDuePartitions(status int, partitionSize int) ([]data.StandingInstructionPartition, error)
	RetrieveDuePage(status int, minAccountKey, maxAccountKey int64, afterPriority *int, afterID *int64, limit int) ([]data.StandingInstructionData, error)
	RetriveLoanDuesData(loanID int64) (*data.StandingInstructionDuesData, error)
}
