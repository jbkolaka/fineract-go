package handler

import (
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data/request"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data/response"
)

type StandingInstructionCreationRequest = request.StandingInstructionCreationRequest
type StandingInstructionCreateResponse = response.StandingInstructionCreateResponse
type StandingInstructionUpdateRequest = request.StandingInstructionUpdateRequest
type StandingInstructionUpdateResponse = response.StandingInstructionUpdateResponse
type StandingInstructionDeleteRequest = request.StandingInstructionDeleteRequest
type StandingInstructionDeleteResponse = response.StandingInstructionDeleteResponse
type StandingInstructionSearchParam = request.StandingInstructionSearchParam
type AccountTransferRequest = request.AccountTransferRequest
type AccountTransSearchParam = request.AccountTransSearchParam
type StandingInstructionData = data.StandingInstructionData
type StandingInstructionDTO = data.StandingInstructionDTO
type AccountTransferData = data.AccountTransferData
type SearchParameters = data.SearchParameters
