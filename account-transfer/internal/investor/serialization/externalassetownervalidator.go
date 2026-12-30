package serialization

import (
	"strings"
	"testing"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/exception"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/investor/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	settlementModel                       = "SETTLEMENT_MODEL"
	excludedTransactionTypes              = "EXCLUDED_TRANSACTION_TYPES"
	buyDownFeeAmortizationStrategy        = "BUY_DOWN_FEE_AMORTIZATION_STRATEGY"
	capitalizedIncomeAmortizationStrategy = "CAPITALIZED_INCOME_AMORTIZATION_STRATEGY"
)

func newTestValidator() *ExternalAssetOwnerAttributeValidator {
	return NewExternalAssetOwnerAttributeValidator(serialization.NewFromJSONHelper(), service.NewExternalAssetOwnerLoanProductAttributeProvider())
}

func TestValidRequestPasses(t *testing.T) {
	underTest := newTestValidator()
	err := underTest.ValidateRequest(jsonBody(settlementModel, "DELAYED_SETTLEMENT"), settlementModel, "DELAYED_SETTLEMENT")
	assert.NoError(t, err)
}

func TestUnsupportedParameterIsRejected(t *testing.T) {
	underTest := newTestValidator()
	body := `{"attributeKey":"SETTLEMENT_MODEL","attributeValue":"DELAYED_SETTLEMENT","loanId":1}`

	err := underTest.ValidateRequest(body, settlementModel, "DELAYED_SETTLEMENT")
	require.Error(t, err)
	var unsupported *exception.UnsupportedParameterException
	require.ErrorAs(t, err, &unsupported)
	assert.Equal(t, []string{"loanId"}, unsupported.UnsupportedParameters())
}

func TestInvalidRequestFieldIsReported(t *testing.T) {
	cases := []struct {
		name              string
		attributeKey      string
		attributeValue    string
		expectedErrorCode string
	}{
		{"blank key", " ", "DELAYED_SETTLEMENT", "validation.msg.loanproductattribute.attributeKey.cannot.be.blank"},
		{"blank value", settlementModel, " ", "validation.msg.loanproductattribute.attributeValue.cannot.be.blank"},
		{"key longer than 255", strings.Repeat("K", 256), "DELAYED_SETTLEMENT", "validation.msg.loanproductattribute.attributeKey.exceeds.max.length"},
		{"value longer than 2000", excludedTransactionTypes, strings.Repeat("V", 2001), "validation.msg.loanproductattribute.attributeValue.exceeds.max.length"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			underTest := newTestValidator()
			err := underTest.ValidateRequest(jsonBody(tc.attributeKey, tc.attributeValue), tc.attributeKey, tc.attributeValue)
			require.Error(t, err)
			var validationErr *exception.PlatformAPIDataValidationException
			require.ErrorAs(t, err, &validationErr)
			var codes []string
			for _, e := range validationErr.Errors() {
				codes = append(codes, e.UserMessageGlobalisationCode())
			}
			assert.Equal(t, []string{tc.expectedErrorCode}, codes)
		})
	}
}

func TestValidValueIsNormalised(t *testing.T) {
	cases := []struct {
		name                    string
		attributeKey            string
		attributeValue          string
		expectedNormalisedValue string
	}{
		{"settlement model kept as is", settlementModel, "DEFAULT_SETTLEMENT", "DEFAULT_SETTLEMENT"},
		{"excluded types trimmed", excludedTransactionTypes, "REPAYMENT , BUY_DOWN_FEE", "REPAYMENT,BUY_DOWN_FEE"},
		{"buy down fee strategy upper-cased", buyDownFeeAmortizationStrategy, "immediate", "IMMEDIATE"},
		{"capitalized income strategy upper-cased", capitalizedIncomeAmortizationStrategy, "Deferred", "DEFERRED"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			underTest := newTestValidator()
			got, err := underTest.ValidateAndNormalize(tc.attributeKey, tc.attributeValue)
			require.NoError(t, err)
			assert.Equal(t, tc.expectedNormalisedValue, got)
		})
	}
}

func TestInvalidValueOfKnownKeyIsRejectedWithInvalidAttributeValue(t *testing.T) {
	underTest := newTestValidator()
	_, err := underTest.ValidateAndNormalize(buyDownFeeAmortizationStrategy, "SOMETIMES")
	require.Error(t, err)
	var invalidValue *investorexception.ExternalAssetOwnerLoanProductAttributeInvalidValueException
	require.ErrorAs(t, err, &invalidValue)
	assert.Equal(t, "error.msg.externalAssetOwnerLoanProductAttribute.invalidAttributeValue", invalidValue.GlobalisationMessageCode())
}

func TestDuplicateExcludedTypeIsRejectedWithInvalidAttributeValue(t *testing.T) {
	underTest := newTestValidator()
	_, err := underTest.ValidateAndNormalize(excludedTransactionTypes, "REPAYMENT,REPAYMENT")
	require.Error(t, err)
	var invalidValue *investorexception.ExternalAssetOwnerLoanProductAttributeInvalidValueException
	require.ErrorAs(t, err, &invalidValue)
	assert.Equal(t, "error.msg.externalAssetOwnerLoanProductAttribute.invalidAttributeValue", invalidValue.GlobalisationMessageCode())
}

func TestUnknownKeyOrInvalidSettlementModelKeepsTheSettlementAttributeErrorCode(t *testing.T) {
	cases := []struct {
		name           string
		attributeKey   string
		attributeValue string
	}{
		{"unknown key", "UNKNOWN_KEY", "DELAYED_SETTLEMENT"},
		{"invalid settlement model", settlementModel, "WEEKLY_SETTLEMENT"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			underTest := newTestValidator()
			_, err := underTest.ValidateAndNormalize(tc.attributeKey, tc.attributeValue)
			require.Error(t, err)
			var invalidSettlement *investorexception.ExternalAssetOwnerLoanProductAttributeInvalidSettlementAttributeException
			require.ErrorAs(t, err, &invalidSettlement)
			assert.Equal(t, "error.msg.externalAssetOwnerLoanProductAttribute.invalidSettlementAttribute", invalidSettlement.GlobalisationMessageCode())
		})
	}
}

func jsonBody(attributeKey, attributeValue string) string {
	return `{"attributeKey":"` + attributeKey + `","attributeValue":"` + attributeValue + `"}`
}
