package serialization

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/data/attribute"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/exception"
)

// ExternalAssetOwnerAttributeValidator validates and normalizes external asset
// owner loan product attribute requests.
type ExternalAssetOwnerAttributeValidator struct {
	fromAPIJSONHelper *serialization.FromJSONHelper
	attributeProvider investorservice.ExternalAssetOwnerLoanProductAttributeProvider
}

const (
	attributeKeyMaxLength   = 255
	attributeValueMaxLength = 2000
)

var supportedParameters = map[string]struct{}{
	investordata.AttributeKey:   {},
	investordata.AttributeValue: {},
}

func NewExternalAssetOwnerAttributeValidator(
	fromAPIJSONHelper *serialization.FromJSONHelper,
	attributeProvider investorservice.ExternalAssetOwnerLoanProductAttributeProvider,
) *ExternalAssetOwnerAttributeValidator {
	return &ExternalAssetOwnerAttributeValidator{
		fromAPIJSONHelper: fromAPIJSONHelper,
		attributeProvider: attributeProvider,
	}
}

// ValidateRequest validates the raw JSON request and the extracted attribute
// key/value.
func (v *ExternalAssetOwnerAttributeValidator) ValidateRequest(apiRequestBodyAsJSON, attributeKey, attributeValue string) error {
	var typeOfMap map[string]interface{}
	if err := v.fromAPIJSONHelper.CheckForUnsupportedParameters(&typeOfMap, apiRequestBodyAsJSON, supportedParameters); err != nil {
		return err
	}

	var dataValidationErrors []*data.APIParameterError
	baseDataValidator := data.NewDataValidatorBuilder(&dataValidationErrors).Resource("loanproductattribute")
	baseDataValidator.Reset().Parameter(investordata.AttributeKey).Value(attributeKey).
		NotBlank().NotExceedingLengthOf(attributeKeyMaxLength)
	baseDataValidator.Reset().Parameter(investordata.AttributeValue).Value(attributeValue).
		NotBlank().NotExceedingLengthOf(attributeValueMaxLength)

	if len(dataValidationErrors) > 0 {
		return exception.NewPlatformAPIDataValidationException(
			"validation.msg.validation.errors.exist", "Validation errors exist.", dataValidationErrors)
	}
	return nil
}

// ValidateAndNormalize validates the attribute value for the given key and
// returns its normalized form.
func (v *ExternalAssetOwnerAttributeValidator) ValidateAndNormalize(attributeKey, attributeValue string) (string, error) {
	var attributesWithKey []attribute.ExternalAssetOwnerLoanProductAttribute
	for _, attr := range v.attributeProvider.RetrieveAll() {
		if attr.AttributeKey() == attributeKey {
			attributesWithKey = append(attributesWithKey, attr)
		}
	}
	for _, attr := range attributesWithKey {
		if attr.Validate(attributeValue) {
			return attr.Normalize(attributeValue), nil
		}
	}
	for _, attr := range attributesWithKey {
		if _, isSettlementModel := attr.(*attribute.SettlementModelExternalAssetOwnerLoanProductAttribute); !isSettlementModel {
			return "", investorexception.NewExternalAssetOwnerLoanProductAttributeInvalidValueException(attributeKey)
		}
	}
	// unknown keys and invalid settlement models keep their original error code for backward compatibility
	return "", investorexception.NewExternalAssetOwnerLoanProductAttributeInvalidSettlementAttributeException(
		"The given attribute key or attribute value is not valid.")
}
