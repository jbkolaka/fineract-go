package api

import (
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data/request"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data/response"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

type AccountTransferData = data.AccountTransferData
type PortfolioAccountData = data.PortfolioAccountData
type OfficeData = data.OfficeData
type ClientData = data.ClientData
type SearchParameters = data.SearchParameters
type Page[T any] = data.Page[T]
type AccountTransSearchParam = request.AccountTransSearchParam
type AccountTransferRequest = request.AccountTransferRequest
type CommandProcessingResult = core.CommandProcessingResult
type EnumOptionData = core.EnumOptionData

type StandingInstructionData = data.StandingInstructionData
type StandingInstructionDTO = data.StandingInstructionDTO
type StandingInstructionHistoryData = data.StandingInstructionHistoryData
type StandingInstructionSearchParam = request.StandingInstructionSearchParam
type StandingInstructionCreationRequest = request.StandingInstructionCreationRequest
type StandingInstructionUpdateRequest = request.StandingInstructionUpdateRequest
type StandingInstructionDeleteRequest = request.StandingInstructionDeleteRequest
type StandingInstructionCreateResponse = response.StandingInstructionCreateResponse
type StandingInstructionUpdateResponse = response.StandingInstructionUpdateResponse
type StandingInstructionDeleteResponse = response.StandingInstructionDeleteResponse

const (
	AccountTransferResourceName = "accounttransfer"

	// Transaction parameters
	TransferDateParamName        = "transferDate"
	TransferTimeParamName        = "transferTime"
	TransferAmountParamName      = "transferAmount"
	TransferDescriptionParamName = "transferDescription"
	CurrencyParamName            = "currency"
)

// ResponseDataParameters matches the class-level parameters of AccountTransferData.
// Where possible, response parameters match request parameters.
var ResponseDataParameters = map[string]struct{}{
	account.IDParamName:          {},
	TransferDescriptionParamName: {},
	CurrencyParamName:            {},
}
