package data

import (
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/client/api"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/transfer/api"
)

type TransfersDataValidator struct {
	fromAPIJsonHelper *serialization.FromJsonHelper
}

func NewTransfersDataValidator(fromAPIJsonHelper *serialization.FromJsonHelper) *TransfersDataValidator {
	return &TransfersDataValidator{fromAPIJsonHelper: fromAPIJsonHelper}
}

var proposeClientTransferDataParameters = map[string]struct{}{
	api.LocaleParamName:              {},
	api.DateFormatParamName:          {},
	api.DestinationOfficeIDParamName: {},
	api.TransferActiveLoans:          {},
	api.Note:                         {},
	api.TransferDate:                 {},
}

var acceptClientTransferDataParameters = map[string]struct{}{
	api.NewStaffIDParamName:         {},
	api.DestinationGroupIDParamName: {},
	api.Note:                        {},
}

var proposeAndAcceptClientTransferDataParameters = map[string]struct{}{
	api.LocaleParamName:              {},
	api.DateFormatParamName:          {},
	api.DestinationOfficeIDParamName: {},
	api.TransferActiveLoans:          {},
	api.NewStaffIDParamName:          {},
	api.DestinationGroupIDParamName:  {},
	api.Note:                         {},
}

var rejectClientTransferDataParameters = map[string]struct{}{
	api.Note: {},
}

var withdrawClientTransferDataParameters = map[string]struct{}{
	api.Note: {},
}

func throwExceptionIfValidationWarningsExist(dataValidationErrors []*data.APIParameterError) error {
	if len(dataValidationErrors) > 0 {
		return exception.NewPlatformAPIDataValidationException(dataValidationErrors)
	}
	return nil
}

func (v *TransfersDataValidator) ValidateForProposeClientTransfer(jsonStr string) error {
	if strings.TrimSpace(jsonStr) == "" {
		return exception.NewInvalidJSONException()
	}

	var typeOfMap map[string]interface{}
	v.fromAPIJsonHelper.CheckForUnsupportedParameters(&typeOfMap, jsonStr, proposeClientTransferDataParameters)

	element, err := v.fromAPIJsonHelper.Parse(jsonStr)
	if err != nil {
		return err
	}

	var dataValidationErrors []*data.APIParameterError
	baseDataValidator := data.NewDataValidatorBuilder(dataValidationErrors).
		Resource(clientapi.ClientResourceName)

	destinationOfficeID := v.fromAPIJsonHelper.ExtractLongNamed(api.DestinationOfficeIDParamName, element)
	baseDataValidator.Reset().Parameter(api.DestinationOfficeIDParamName).Value(destinationOfficeID).NotNull().
		IntegerGreaterThanZero()

	v.validateNote(baseDataValidator, element)

	return throwExceptionIfValidationWarningsExist(dataValidationErrors)
}

func (v *TransfersDataValidator) ValidateForAcceptClientTransfer(jsonStr string) error {
	if strings.TrimSpace(jsonStr) == "" {
		return exception.NewInvalidJSONException()
	}

	var typeOfMap map[string]interface{}
	v.fromAPIJsonHelper.CheckForUnsupportedParameters(&typeOfMap, jsonStr, acceptClientTransferDataParameters)

	var dataValidationErrors []*data.APIParameterError
	baseDataValidator := data.NewDataValidatorBuilder(dataValidationErrors).
		Resource(clientapi.ClientResourceName)

	element, err := v.fromAPIJsonHelper.Parse(jsonStr)
	if err != nil {
		return err
	}

	if v.fromAPIJsonHelper.ParameterExists(api.NewStaffIDParamName, element) {
		newStaffID := v.fromAPIJsonHelper.ExtractLongNamed(api.NewStaffIDParamName, element)
		baseDataValidator.Reset().Parameter(api.NewStaffIDParamName).Value(newStaffID).NotNull().
			IntegerGreaterThanZero()
	}

	if v.fromAPIJsonHelper.ParameterExists(api.DestinationGroupIDParamName, element) {
		destinationGroupID := v.fromAPIJsonHelper.ExtractLongNamed(api.DestinationGroupIDParamName, element)
		baseDataValidator.Reset().Parameter(api.DestinationGroupIDParamName).Value(destinationGroupID).NotNull().
			IntegerGreaterThanZero()
	}

	v.validateNote(baseDataValidator, element)

	return throwExceptionIfValidationWarningsExist(dataValidationErrors)
}

func (v *TransfersDataValidator) ValidateForProposeAndAcceptClientTransfer(jsonStr string) error {
	if strings.TrimSpace(jsonStr) == "" {
		return exception.NewInvalidJSONException()
	}

	var typeOfMap map[string]interface{}
	v.fromAPIJsonHelper.CheckForUnsupportedParameters(&typeOfMap, jsonStr, proposeAndAcceptClientTransferDataParameters)

	var dataValidationErrors []*data.APIParameterError
	baseDataValidator := data.NewDataValidatorBuilder(dataValidationErrors).
		Resource(clientapi.ClientResourceName)

	element, err := v.fromAPIJsonHelper.Parse(jsonStr)
	if err != nil {
		return err
	}

	destinationOfficeID := v.fromAPIJsonHelper.ExtractLongNamed(api.DestinationOfficeIDParamName, element)
	baseDataValidator.Reset().Parameter(api.DestinationOfficeIDParamName).Value(destinationOfficeID).NotNull().
		IntegerGreaterThanZero()

	if v.fromAPIJsonHelper.ParameterExists(api.NewStaffIDParamName, element) {
		newStaffID := v.fromAPIJsonHelper.ExtractLongNamed(api.NewStaffIDParamName, element)
		baseDataValidator.Reset().Parameter(api.NewStaffIDParamName).Value(newStaffID).NotNull().
			IntegerGreaterThanZero()
	}

	if v.fromAPIJsonHelper.ParameterExists(api.DestinationGroupIDParamName, element) {
		destinationGroupID := v.fromAPIJsonHelper.ExtractLongNamed(api.DestinationGroupIDParamName, element)
		baseDataValidator.Reset().Parameter(api.DestinationGroupIDParamName).Value(destinationGroupID).NotNull().
			IntegerGreaterThanZero()
	}

	v.validateNote(baseDataValidator, element)

	return throwExceptionIfValidationWarningsExist(dataValidationErrors)
}

func (v *TransfersDataValidator) ValidateForRejectClientTransfer(jsonStr string) error {
	if strings.TrimSpace(jsonStr) == "" {
		return exception.NewInvalidJSONException()
	}

	var typeOfMap map[string]interface{}
	v.fromAPIJsonHelper.CheckForUnsupportedParameters(&typeOfMap, jsonStr, rejectClientTransferDataParameters)

	var dataValidationErrors []*data.APIParameterError
	baseDataValidator := data.NewDataValidatorBuilder(dataValidationErrors).
		Resource(clientapi.ClientResourceName)

	element, err := v.fromAPIJsonHelper.Parse(jsonStr)
	if err != nil {
		return err
	}

	v.validateNote(baseDataValidator, element)

	return throwExceptionIfValidationWarningsExist(dataValidationErrors)
}

func (v *TransfersDataValidator) ValidateForWithdrawClientTransfer(jsonStr string) error {
	if strings.TrimSpace(jsonStr) == "" {
		return exception.NewInvalidJSONException()
	}

	var typeOfMap map[string]interface{}
	v.fromAPIJsonHelper.CheckForUnsupportedParameters(&typeOfMap, jsonStr, withdrawClientTransferDataParameters)

	var dataValidationErrors []*data.APIParameterError
	baseDataValidator := data.NewDataValidatorBuilder(dataValidationErrors).
		Resource(clientapi.ClientResourceName)

	element, err := v.fromAPIJsonHelper.Parse(jsonStr)
	if err != nil {
		return err
	}

	v.validateNote(baseDataValidator, element)

	return throwExceptionIfValidationWarningsExist(dataValidationErrors)
}

func (v *TransfersDataValidator) validateNote(baseDataValidator *data.DataValidatorBuilder, element *serialization.JsonElement) {
	note := v.fromAPIJsonHelper.ExtractStringNamed(api.Note, element)
	baseDataValidator.Reset().Parameter(api.Note).Value(note).NotExceedingLengthOf(1000)
}
