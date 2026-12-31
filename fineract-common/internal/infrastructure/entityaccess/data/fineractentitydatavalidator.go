package data

import (
	"context"
	"fmt"
	"strings"
	"time"
)

const (
	fineractEntityResourceName = "FineractEntity"
	relIdParam                 = "relId"
	fromEntityTypeParam        = "fromId"
	toEntityTypeParam          = "toId"
	startDateParam             = "startDate"
	endDateParam               = "endDate"
	localeParam                = "locale"
	dateFormatParam            = "dateFormat"
)

var createEntityMappingRequestDataParameters = []string{
	fromEntityTypeParam,
	toEntityTypeParam,
	startDateParam,
	localeParam,
	dateFormatParam,
	endDateParam,
}

var updateEntityMappingRequestDataParameters = []string{
	relIdParam,
	fromEntityTypeParam,
	toEntityTypeParam,
	startDateParam,
	localeParam,
	dateFormatParam,
	endDateParam,
}

type ApiParameterError struct {
	ParameterName string
	Message       string
}

type DataValidatorBuilder interface {
	Resource(resource string) DataValidatorBuilder
	Reset() DataValidatorBuilder
	Parameter(parameter string) DataValidatorBuilder
	Value(value any) DataValidatorBuilder
	NotNull() DataValidatorBuilder
	IntegerGreaterThanZero() DataValidatorBuilder
	AnyOfNotNull(values ...any) DataValidatorBuilder
	Errors() []ApiParameterError
}

type FromJsonHelper interface {
	CheckForUnsupportedParameters(jsonStr string, supportedParameters []string) error
	Parse(jsonStr string) (map[string]any, error)
	ParameterExists(parameter string, element map[string]any) bool
	ExtractLongNamed(parameter string, element map[string]any) (*int64, error)
	ExtractStringNamed(parameter string, element map[string]any) (*string, error)
	ExtractLocalDateNamed(parameter string, element map[string]any) (*time.Time, error)
}

type OfficeRepositoryWrapper interface {
	FindOneWithNotFoundDetection(ctx context.Context, id int64) error
}

type LoanProductRepository interface {
	ExistsById(ctx context.Context, id int64) (bool, error)
}

type SavingsProductRepository interface {
	ExistsById(ctx context.Context, id int64) (bool, error)
}

type ChargeRepositoryWrapper interface {
	FindOneWithNotFoundDetection(ctx context.Context, id int64) error
}

type RoleRepository interface {
	ExistsById(ctx context.Context, id int64) (bool, error)
}

type InvalidJsonError struct{}

func (e *InvalidJsonError) Error() string {
	return "invalid or blank JSON"
}

type PlatformApiDataValidationError struct {
	Errors []ApiParameterError
}

func (e *PlatformApiDataValidationError) Error() string {
	return fmt.Sprintf("validation errors exist: %v", e.Errors)
}

type LoanProductNotFoundError struct {
	ID int64
}

func (e *LoanProductNotFoundError) Error() string {
	return fmt.Sprintf("loan product with identifier %d does not exist", e.ID)
}

type SavingsProductNotFoundError struct {
	ID int64
}

func (e *SavingsProductNotFoundError) Error() string {
	return fmt.Sprintf("savings product with identifier %d does not exist", e.ID)
}

type RoleNotFoundError struct {
	ID int64
}

func (e *RoleNotFoundError) Error() string {
	return fmt.Sprintf("role with identifier %d does not exist", e.ID)
}

type FineractEntityDataValidator struct {
	fromApiJsonHelper        FromJsonHelper
	officeRepositoryWrapper  OfficeRepositoryWrapper
	loanProductRepository    LoanProductRepository
	savingsProductRepository SavingsProductRepository
	chargeRepositoryWrapper  ChargeRepositoryWrapper
	roleRepository           RoleRepository
	newDataValidatorBuilder  func() DataValidatorBuilder
}

func NewFineractEntityDataValidator(
	fromApiJsonHelper FromJsonHelper,
	officeRepositoryWrapper OfficeRepositoryWrapper,
	loanProductRepository LoanProductRepository,
	savingsProductRepository SavingsProductRepository,
	chargeRepositoryWrapper ChargeRepositoryWrapper,
	roleRepository RoleRepository,
	newDataValidatorBuilder func() DataValidatorBuilder,
) *FineractEntityDataValidator {
	return &FineractEntityDataValidator{
		fromApiJsonHelper:        fromApiJsonHelper,
		officeRepositoryWrapper:  officeRepositoryWrapper,
		loanProductRepository:    loanProductRepository,
		savingsProductRepository: savingsProductRepository,
		chargeRepositoryWrapper:  chargeRepositoryWrapper,
		roleRepository:           roleRepository,
		newDataValidatorBuilder:  newDataValidatorBuilder,
	}
}

func (v *FineractEntityDataValidator) ValidateForCreate(jsonStr string) error {
	if strings.TrimSpace(jsonStr) == "" {
		return &InvalidJsonError{}
	}

	if err := v.fromApiJsonHelper.CheckForUnsupportedParameters(jsonStr, createEntityMappingRequestDataParameters); err != nil {
		return err
	}

	element, err := v.fromApiJsonHelper.Parse(jsonStr)
	if err != nil {
		return err
	}

	baseDataValidator := v.newDataValidatorBuilder().Resource(fineractEntityResourceName)

	if v.fromApiJsonHelper.ParameterExists(fromEntityTypeParam, element) {
		fromId, err := v.fromApiJsonHelper.ExtractLongNamed(fromEntityTypeParam, element)
		if err != nil {
			return err
		}
		baseDataValidator.Reset().Parameter(fromEntityTypeParam).Value(fromId).NotNull().IntegerGreaterThanZero()
	}

	if v.fromApiJsonHelper.ParameterExists(toEntityTypeParam, element) {
		toId, err := v.fromApiJsonHelper.ExtractLongNamed(toEntityTypeParam, element)
		if err != nil {
			return err
		}
		baseDataValidator.Reset().Parameter(toEntityTypeParam).Value(toId).NotNull().IntegerGreaterThanZero()
	}

	if v.fromApiJsonHelper.ParameterExists(startDateParam, element) {
		startDate, err := v.fromApiJsonHelper.ExtractLocalDateNamed(startDateParam, element)
		if err != nil {
			return err
		}
		baseDataValidator.Reset().Parameter(startDateParam).Value(startDate)
	}

	if v.fromApiJsonHelper.ParameterExists(endDateParam, element) {
		endDate, err := v.fromApiJsonHelper.ExtractLocalDateNamed(endDateParam, element)
		if err != nil {
			return err
		}
		baseDataValidator.Reset().Parameter(endDateParam).Value(endDate)
	}

	return throwExceptionIfValidationWarningsExist(baseDataValidator.Errors())
}

func throwExceptionIfValidationWarningsExist(dataValidationErrors []ApiParameterError) error {
	if len(dataValidationErrors) > 0 {
		return &PlatformApiDataValidationError{Errors: dataValidationErrors}
	}
	return nil
}

func (v *FineractEntityDataValidator) CheckForEntity(ctx context.Context, relId string, fromId, toId int64) error {
	switch relId {
	case "1":
		if err := v.CheckForOffice(ctx, fromId); err != nil {
			return err
		}
		return v.CheckForLoanProducts(ctx, toId)
	case "2":
		if err := v.CheckForOffice(ctx, fromId); err != nil {
			return err
		}
		return v.CheckForSavingsProducts(ctx, toId)
	case "3":
		if err := v.CheckForOffice(ctx, fromId); err != nil {
			return err
		}
		return v.CheckForCharges(ctx, toId)
	case "4":
		if err := v.CheckForRoles(ctx, fromId); err != nil {
			return err
		}
		return v.CheckForLoanProducts(ctx, toId)
	case "5":
		if err := v.CheckForRoles(ctx, fromId); err != nil {
			return err
		}
		return v.CheckForSavingsProducts(ctx, toId)
	}
	return nil
}

func (v *FineractEntityDataValidator) CheckForOffice(ctx context.Context, id int64) error {
	return v.officeRepositoryWrapper.FindOneWithNotFoundDetection(ctx, id)
}

func (v *FineractEntityDataValidator) CheckForLoanProducts(ctx context.Context, id int64) error {
	exists, err := v.loanProductRepository.ExistsById(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return &LoanProductNotFoundError{ID: id}
	}
	return nil
}

func (v *FineractEntityDataValidator) CheckForSavingsProducts(ctx context.Context, id int64) error {
	exists, err := v.savingsProductRepository.ExistsById(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return &SavingsProductNotFoundError{ID: id}
	}
	return nil
}

func (v *FineractEntityDataValidator) CheckForCharges(ctx context.Context, id int64) error {
	return v.chargeRepositoryWrapper.FindOneWithNotFoundDetection(ctx, id)
}

func (v *FineractEntityDataValidator) CheckForRoles(ctx context.Context, id int64) error {
	exists, err := v.roleRepository.ExistsById(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return &RoleNotFoundError{ID: id}
	}
	return nil
}

func (v *FineractEntityDataValidator) ValidateForUpdate(jsonStr string) error {
	if strings.TrimSpace(jsonStr) == "" {
		return &InvalidJsonError{}
	}

	if err := v.fromApiJsonHelper.CheckForUnsupportedParameters(jsonStr, updateEntityMappingRequestDataParameters); err != nil {
		return err
	}

	element, err := v.fromApiJsonHelper.Parse(jsonStr)
	if err != nil {
		return err
	}

	baseDataValidator := v.newDataValidatorBuilder().Resource(fineractEntityResourceName)

	atLeastOneParameterPassedForUpdate := false
	if v.fromApiJsonHelper.ParameterExists(fromEntityTypeParam, element) {
		atLeastOneParameterPassedForUpdate = true
		fromEntityType, err := v.fromApiJsonHelper.ExtractStringNamed(fromEntityTypeParam, element)
		if err != nil {
			return err
		}
		baseDataValidator.Reset().Parameter(fromEntityTypeParam).Value(fromEntityType)
	}

	if v.fromApiJsonHelper.ParameterExists(toEntityTypeParam, element) {
		atLeastOneParameterPassedForUpdate = true
		toEntityType, err := v.fromApiJsonHelper.ExtractStringNamed(toEntityTypeParam, element)
		if err != nil {
			return err
		}
		baseDataValidator.Reset().Parameter(toEntityTypeParam).Value(toEntityType)
	}

	if v.fromApiJsonHelper.ParameterExists(toEntityTypeParam, element) {
		atLeastOneParameterPassedForUpdate = true
	}

	if v.fromApiJsonHelper.ParameterExists(startDateParam, element) {
		atLeastOneParameterPassedForUpdate = true
	}

	if v.fromApiJsonHelper.ParameterExists(endDateParam, element) {
		atLeastOneParameterPassedForUpdate = true
	}

	if !atLeastOneParameterPassedForUpdate {
		var forceError any = nil
		baseDataValidator.Reset().AnyOfNotNull(forceError)
	}

	return throwExceptionIfValidationWarningsExist(baseDataValidator.Errors())
}
