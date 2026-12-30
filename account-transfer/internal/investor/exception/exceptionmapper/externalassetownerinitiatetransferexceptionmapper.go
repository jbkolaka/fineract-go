package exceptionmapper

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/exception"
)

// ExternalAssetOwnerInitiateTransferExceptionMapper maps
// ExternalAssetOwnerInitiateTransferException to a 403 Forbidden JSON response.
type ExternalAssetOwnerInitiateTransferExceptionMapper struct{}

func NewExternalAssetOwnerInitiateTransferExceptionMapper() *ExternalAssetOwnerInitiateTransferExceptionMapper {
	return &ExternalAssetOwnerInitiateTransferExceptionMapper{}
}

// ToResponse converts the exception into an HTTP 403 response with a general
// API parameter error payload.
func (m *ExternalAssetOwnerInitiateTransferExceptionMapper) ToResponse(ex *investorexception.ExternalAssetOwnerInitiateTransferException) (int, *data.APIParameterError, error) {
	globalisationMessageCode := "error.msg.external.asset.owner.initiate"
	defaultUserMessage := ex.Error()
	log.Printf("warn: Exception occurred %v", exception.FindMostSpecificException(ex))

	apiError := data.GeneralError(globalisationMessageCode, defaultUserMessage)

	return http.StatusForbidden, apiError, nil
}

// AsHTTPHandler returns an http.HandlerFunc-compatible mapper that writes the
// JSON response. Use this if your router expects an http.Handler rather than a
// status/body/error triple.
func (m *ExternalAssetOwnerInitiateTransferExceptionMapper) AsHTTPHandler() func(ex *investorexception.ExternalAssetOwnerInitiateTransferException, w http.ResponseWriter) {
	return func(ex *investorexception.ExternalAssetOwnerInitiateTransferException, w http.ResponseWriter) {
		status, apiError, err := m.ToResponse(ex)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(apiError)
	}
}
