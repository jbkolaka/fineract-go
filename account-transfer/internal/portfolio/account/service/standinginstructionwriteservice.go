// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/service/StandingInstructionWriteService.java
package service

import (
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data/request"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data/response"
)

// StandingInstructionWriteService mirrors
// org.apache.fineract.portfolio.account.service.StandingInstructionWriteService.
type StandingInstructionWriteService interface {
	Create(req *request.StandingInstructionCreationRequest) (*response.StandingInstructionCreateResponse, error)
	Update(req *request.StandingInstructionUpdateRequest) (*response.StandingInstructionUpdateResponse, error)
	Delete(req *request.StandingInstructionDeleteRequest) (*response.StandingInstructionDeleteResponse, error)
}
