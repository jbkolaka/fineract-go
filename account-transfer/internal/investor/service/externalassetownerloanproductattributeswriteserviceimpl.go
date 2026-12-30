package service

import (
	"strconv"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
	investordata "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
	investorexception "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/exception"
	investorserialization "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/serialization"
	loanproductdomain "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanproduct/domain"
	loanproductexception "github.com/jbkolaka/fineract-go/loan/internal/portfolio/loanproduct/exception"
)

// ExternalAssetOwnerLoanProductAttributesWriteServiceImpl implements
// ExternalAssetOwnerLoanProductAttributesWriteService.
type ExternalAssetOwnerLoanProductAttributesWriteServiceImpl struct {
	fromAPIJSONHelper                                 *serialization.FromJSONHelper
	externalAssetOwnerLoanProductAttributesRepository investordomain.ExternalAssetOwnerLoanProductAttributesRepository
	loanProductRepository                             loanproductdomain.LoanProductRepository
	attributeValidator                                *investorserialization.ExternalAssetOwnerAttributeValidator
}

func NewExternalAssetOwnerLoanProductAttributesWriteServiceImpl(
	fromAPIJSONHelper *serialization.FromJSONHelper,
	externalAssetOwnerLoanProductAttributesRepository investordomain.ExternalAssetOwnerLoanProductAttributesRepository,
	loanProductRepository loanproductdomain.LoanProductRepository,
	attributeValidator *investorserialization.ExternalAssetOwnerAttributeValidator,
) *ExternalAssetOwnerLoanProductAttributesWriteServiceImpl {
	return &ExternalAssetOwnerLoanProductAttributesWriteServiceImpl{
		fromAPIJSONHelper: fromAPIJSONHelper,
		externalAssetOwnerLoanProductAttributesRepository: externalAssetOwnerLoanProductAttributesRepository,
		loanProductRepository:                             loanProductRepository,
		attributeValidator:                                attributeValidator,
	}
}

var _ ExternalAssetOwnerLoanProductAttributesWriteService = (*ExternalAssetOwnerLoanProductAttributesWriteServiceImpl)(nil)

func (s *ExternalAssetOwnerLoanProductAttributesWriteServiceImpl) CreateExternalAssetOwnerLoanProductAttribute(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	json, err := s.fromAPIJSONHelper.Parse(command.JSON())
	if err != nil {
		return nil, err
	}
	attributeKey := s.fromAPIJSONHelper.ExtractStringNamed(investordata.AttributeKey, json)
	attributeValue := s.fromAPIJSONHelper.ExtractStringNamed(investordata.AttributeValue, json)
	loanProductID := command.ProductID()
	if err := s.attributeValidator.ValidateRequest(command.JSON(), attributeKey, attributeValue); err != nil {
		return nil, err
	}
	normalizedAttributeValue, err := s.attributeValidator.ValidateAndNormalize(attributeKey, attributeValue)
	if err != nil {
		return nil, err
	}
	if err := s.validateLoanProductExistsAndAttributeDoesNotExist(loanProductID, attributeKey); err != nil {
		return nil, err
	}
	newAttribute := createExternalAssetOwnerLoanProductAttribute(loanProductID, attributeKey, normalizedAttributeValue)
	if _, err := s.externalAssetOwnerLoanProductAttributesRepository.SaveAndFlush(newAttribute); err != nil {
		return nil, err
	}
	return s.buildResponseData(newAttribute), nil
}

func (s *ExternalAssetOwnerLoanProductAttributesWriteServiceImpl) UpdateExternalAssetOwnerLoanProductAttribute(command *api.JsonCommand, attributeKey, attributeValue string) (*data.CommandProcessingResult, error) {
	loanProductID := command.ProductID()
	attributeID := command.EntityID()
	if err := s.attributeValidator.ValidateRequest(command.JSON(), attributeKey, attributeValue); err != nil {
		return nil, err
	}
	normalizedAttributeValue, err := s.attributeValidator.ValidateAndNormalize(attributeKey, attributeValue)
	if err != nil {
		return nil, err
	}
	if err := s.validateLoanProductExists(loanProductID); err != nil {
		return nil, err
	}
	attributeToUpdate, err := s.getLoanProductAttribute(attributeID)
	if err != nil {
		return nil, err
	}
	if err := s.validateLoanProductAttributeBelongsToLoanProduct(loanProductID, attributeToUpdate); err != nil {
		return nil, err
	}
	if err := s.validateLoanProductAttributeKeysMatch(attributeKey, attributeToUpdate.AttributeKey); err != nil {
		return nil, err
	}
	if attributeToUpdate.AttributeValue != normalizedAttributeValue {
		attributeToUpdate.SetAttributeValue(normalizedAttributeValue)
		if _, err := s.externalAssetOwnerLoanProductAttributesRepository.SaveAndFlush(attributeToUpdate); err != nil {
			return nil, err
		}
	}
	return s.buildResponseData(attributeToUpdate), nil
}

func (s *ExternalAssetOwnerLoanProductAttributesWriteServiceImpl) DeleteExternalAssetOwnerLoanProductAttribute(command *api.JsonCommand) (*data.CommandProcessingResult, error) {
	loanProductID := command.ProductID()
	attributeID := command.EntityID()
	if err := s.validateLoanProductExists(loanProductID); err != nil {
		return nil, err
	}
	attributeToDelete, err := s.getLoanProductAttribute(attributeID)
	if err != nil {
		return nil, err
	}
	if err := s.validateLoanProductAttributeBelongsToLoanProduct(loanProductID, attributeToDelete); err != nil {
		return nil, err
	}
	if err := s.externalAssetOwnerLoanProductAttributesRepository.Delete(attributeToDelete); err != nil {
		return nil, err
	}
	return s.buildResponseData(attributeToDelete), nil
}

func (s *ExternalAssetOwnerLoanProductAttributesWriteServiceImpl) validateLoanProductExistsAndAttributeDoesNotExist(loanProductID int64, attributeKey string) error {
	if err := s.validateLoanProductExists(loanProductID); err != nil {
		return err
	}
	return s.validateLoanProductAttributeDoesNotExist(loanProductID, attributeKey)
}

func (s *ExternalAssetOwnerLoanProductAttributesWriteServiceImpl) validateLoanProductExists(loanProductID int64) error {
	exists, err := s.loanProductRepository.ExistsByID(loanProductID)
	if err != nil {
		return err
	}
	if !exists {
		return loanproductexception.NewLoanProductNotFoundException(loanProductID)
	}
	return nil
}

func (s *ExternalAssetOwnerLoanProductAttributesWriteServiceImpl) validateLoanProductAttributeDoesNotExist(loanProductID int64, attributeKey string) error {
	exists, err := s.externalAssetOwnerLoanProductAttributesRepository.ExistsByLoanProductIDAndKey(loanProductID, attributeKey)
	if err != nil {
		return err
	}
	if exists {
		return investorexception.NewExternalAssetOwnerLoanProductAttributeAlreadyExistsException(
			"attributeKey already exists for the loanProductId: " + strconv.FormatInt(loanProductID, 10) + ". Use PUT call to UPDATE the attribute.")
	}
	return nil
}

func (s *ExternalAssetOwnerLoanProductAttributesWriteServiceImpl) validateLoanProductAttributeBelongsToLoanProduct(loanProductID int64, attribute *investordomain.ExternalAssetOwnerLoanProductAttributes) error {
	if attribute.LoanProductID != loanProductID {
		return investorexception.NewExternalAssetOwnerLoanProductAttributesException(
			"The requested attribute does not belong to the loanProductId: " + strconv.FormatInt(loanProductID, 10) + ".")
	}
	return nil
}

func (s *ExternalAssetOwnerLoanProductAttributesWriteServiceImpl) validateLoanProductAttributeKeysMatch(attributeKeyFromRequest, attributeKeyFromDB string) error {
	if attributeKeyFromRequest != attributeKeyFromDB {
		return investorexception.NewExternalAssetOwnerLoanProductAttributesException(
			"The attribute key of requested update attribute does not match the attribute key from database.")
	}
	return nil
}

func (s *ExternalAssetOwnerLoanProductAttributesWriteServiceImpl) getLoanProductAttribute(attributeID int64) (*investordomain.ExternalAssetOwnerLoanProductAttributes, error) {
	loanProductAttribute, err := s.externalAssetOwnerLoanProductAttributesRepository.FindByID(attributeID)
	if err != nil {
		return nil, err
	}
	if loanProductAttribute == nil {
		return nil, investorexception.NewExternalAssetOwnerLoanProductAttributeNotFoundException(attributeID)
	}
	return loanProductAttribute, nil
}

func createExternalAssetOwnerLoanProductAttribute(loanProductID int64, attributeKey, attributeValue string) *investordomain.ExternalAssetOwnerLoanProductAttributes {
	attribute := &investordomain.ExternalAssetOwnerLoanProductAttributes{}
	attribute.SetLoanProductID(loanProductID)
	attribute.SetAttributeKey(attributeKey)
	attribute.SetAttributeValue(attributeValue)
	return attribute
}

func (s *ExternalAssetOwnerLoanProductAttributesWriteServiceImpl) buildResponseData(savedAttribute *investordomain.ExternalAssetOwnerLoanProductAttributes) *data.CommandProcessingResult {
	return data.NewCommandProcessingResultBuilder().WithEntityID(savedAttribute.LoanProductID).Build()
}
