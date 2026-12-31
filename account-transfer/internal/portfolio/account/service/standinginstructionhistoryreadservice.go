// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/service/StandingInstructionHistoryReadService.java
package service

import (
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data"
)

// StandingInstructionHistoryReadService mirrors
// org.apache.fineract.portfolio.account.service.StandingInstructionHistoryReadService.
type StandingInstructionHistoryReadService interface {
	RetrieveAll(standingInstructionDTO data.StandingInstructionDTO) (*data.Page[data.StandingInstructionHistoryData], error)
}
