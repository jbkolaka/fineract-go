package exceptionmapper

import (
	"encoding/json"
	"log"
	"net/http"

	commexception "github.com/jbkolaka/fineract-go/fineract-common/internal/commands/exception"
	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
)

// RollbackTransactionNotApprovedExceptionMapper maps
// RollbackTransactionNotApprovedException to a 200 response with the result
// JSON.
type RollbackTransactionNotApprovedExceptionMapper struct{}

func NewRollbackTransactionNotApprovedExceptionMapper() *RollbackTransactionNotApprovedExceptionMapper {
	return &RollbackTransactionNotApprovedExceptionMapper{}
}

func (m *RollbackTransactionNotApprovedExceptionMapper) ToResponse(exception *commexception.RollbackTransactionNotApprovedException) Response {
	log.Printf("warn: Exception occurred: %v", coreexception.FindMostSpecificException(exception))
	body, _ := json.Marshal(exception.Result())
	return NewResponse(http.StatusOK, string(body))
}

func (m *RollbackTransactionNotApprovedExceptionMapper) ErrorCode() int {
	return 2000
}
