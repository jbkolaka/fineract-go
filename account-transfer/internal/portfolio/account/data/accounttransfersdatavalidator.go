package data

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// --- Validation Error & Builder Types ---

type APIParameterError struct {
	ResourceName  string `json:"resourceName"`
	ParameterName string `json:"parameterName"`
	Code          string `json:"userMessageGlobalisationCode"`
	Message       string `json:"defaultUserMessage"`
	Value         any    `json:"value,omitempty"`
}

type PlatformDataValidationError struct {
	Errors []APIParameterError `json:"errors"`
}

func (e *PlatformDataValidationError) Error() string {
	return fmt.Sprintf("validation failed with %d error(s)", len(e.Errors))
}

type DataValidatorBuilder struct {
	resource string
	param    string
	errors   *[]APIParameterError
}

func NewDataValidatorBuilder(errs *[]APIParameterError, resource string) *DataValidatorBuilder {
	return &DataValidatorBuilder{
		resource: resource,
		errors:   errs,
	}
}

func (b *DataValidatorBuilder) Parameter(name string) *DataValidatorBuilder {
	b.param = name
	return b
}

func (b *DataValidatorBuilder) AddError(code, msg string, val any) {
	*b.errors = append(*b.errors, APIParameterError{
		ResourceName:  b.resource,
		ParameterName: b.param,
		Code:          code,
		Message:       msg,
		Value:         val,
	})
}

// --- Validator Dependencies & Constants ---

type AccountTransfersDetailValidator interface {
	Validate(raw map[string]any, builder *DataValidatorBuilder)
}

var requestDataParameters = map[string]struct{}{
	"locale":              {},
	"dateFormat":          {},
	"fromOfficeId":        {},
	"fromClientId":        {},
	"fromAccountType":     {},
	"fromAccountId":       {},
	"toOfficeId":          {},
	"toClientId":          {},
	"toAccountType":       {},
	"toAccountId":         {},
	"transferDate":        {},
	"transferTime":        {},
	"transferAmount":      {},
	"transferDescription": {},
	"paymentTypeId":       {},
	"accountNumber":       {},
	"checkNumber":         {},
	"routingCode":         {},
	"receiptNumber":       {},
	"bankNumber":          {},
}

var paymentDetailParameters = []string{
	"accountNumber",
	"checkNumber",
	"routingCode",
	"receiptNumber",
	"bankNumber",
}

// --- Validator Struct & Constructor ---

type AccountTransfersDataValidator struct {
	detailValidator AccountTransfersDetailValidator
}

func NewAccountTransfersDataValidator(detailValidator AccountTransfersDetailValidator) *AccountTransfersDataValidator {
	return &AccountTransfersDataValidator{
		detailValidator: detailValidator,
	}
}

// Validate checks raw JSON payload against Fineract account transfer rules.
func (v *AccountTransfersDataValidator) Validate(rawJSON []byte) error {
	if len(strings.TrimSpace(string(rawJSON))) == 0 {
		return errors.New("invalid JSON: payload cannot be empty")
	}

	var payload map[string]any
	if err := json.Unmarshal(rawJSON, &payload); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}

	if err := checkUnsupportedParameters(payload, requestDataParameters); err != nil {
		return err
	}

	var validationErrors []APIParameterError
	builder := NewDataValidatorBuilder(&validationErrors, "accounttransfer")

	if v.detailValidator != nil {
		v.detailValidator.Validate(payload, builder)
	}

	// Validate transferDate
	dateFormat, _ := payload["dateFormat"].(string)
	transferDateStr, hasDate := payload["transferDate"].(string)
	if !hasDate || strings.TrimSpace(transferDateStr) == "" {
		builder.Parameter("transferDate").AddError("validation.msg.accounttransfer.transferDate.cannot.be.blank", "The parameter transferDate is mandatory.", nil)
	} else if err := validateFineractDate(transferDateStr, dateFormat); err != nil {
		builder.Parameter("transferDate").AddError("validation.msg.accounttransfer.transferDate.invalid", err.Error(), transferDateStr)
	}

	// Validate transferTime (optional ISO offset time, e.g., "14:30:00+05:30" or "09:00:00Z")
	if rawTime, exists := payload["transferTime"]; exists && rawTime != nil {
		timeStr, ok := rawTime.(string)
		if !ok || validateOffsetTime(timeStr) != nil {
			builder.Parameter("transferTime").AddError("validation.msg.accounttransfer.transferTime.invalid", "The parameter transferTime must be a valid offset time.", rawTime)
		}
	}

	// Validate transferAmount (mandatory, > 0)
	rawAmount, hasAmount := payload["transferAmount"]
	if !hasAmount || rawAmount == nil {
		builder.Parameter("transferAmount").AddError("validation.msg.accounttransfer.transferAmount.cannot.be.blank", "The parameter transferAmount is mandatory.", nil)
	} else {
		amount, ok := parseNumericAmount(rawAmount)
		if !ok || amount <= 0 {
			builder.Parameter("transferAmount").AddError("validation.msg.accounttransfer.transferAmount.not.greater.than.zero", "The parameter transferAmount must be greater than 0.", rawAmount)
		}
	}

	// Validate transferDescription (mandatory, non-blank, <= 200 chars)
	rawDesc, hasDesc := payload["transferDescription"]
	descStr, isStr := rawDesc.(string)
	if !hasDesc || !isStr || strings.TrimSpace(descStr) == "" {
		builder.Parameter("transferDescription").AddError("validation.msg.accounttransfer.transferDescription.cannot.be.blank", "The parameter transferDescription is mandatory.", rawDesc)
	} else if utf8.RuneCountInString(descStr) > 200 {
		builder.Parameter("transferDescription").AddError("validation.msg.accounttransfer.transferDescription.exceeds.max.length", "The parameter transferDescription cannot exceed 200 characters.", descStr)
	}

	v.validatePaymentTypeDetails(builder, payload)

	if len(validationErrors) > 0 {
		return &PlatformDataValidationError{Errors: validationErrors}
	}

	return nil
}

func (v *AccountTransfersDataValidator) validatePaymentTypeDetails(builder *DataValidatorBuilder, payload map[string]any) {
	checkPaymentTypeDetails := false

	rawPaymentTypeID, hasPaymentTypeID := payload["paymentTypeId"]
	var paymentTypeID int64
	validPaymentTypeID := false

	if hasPaymentTypeID && rawPaymentTypeID != nil {
		id, ok := parsePositiveInt64(rawPaymentTypeID)
		if !ok {
			builder.Parameter("paymentTypeId").AddError("validation.msg.accounttransfer.paymentTypeId.not.greater.than.zero", "The parameter paymentTypeId must be greater than 0.", rawPaymentTypeID)
		} else {
			paymentTypeID = id
			validPaymentTypeID = true
		}
	}

	for _, paramName := range paymentDetailParameters {
		rawVal, exists := payload[paramName]
		if !exists || rawVal == nil {
			continue
		}
		strVal, ok := rawVal.(string)
		if !ok {
			builder.Parameter(paramName).AddError("validation.msg.accounttransfer."+paramName+".invalid", "The parameter "+paramName+" must be a string.", rawVal)
			continue
		}
		if utf8.RuneCountInString(strVal) > 50 {
			builder.Parameter(paramName).AddError("validation.msg.accounttransfer."+paramName+".exceeds.max.length", "The parameter "+paramName+" cannot exceed 50 characters.", strVal)
		}
		if strVal != "" {
			checkPaymentTypeDetails = true
		}
	}

	if checkPaymentTypeDetails && (!validPaymentTypeID || paymentTypeID <= 0) {
		builder.Parameter("paymentTypeId").AddError("validation.msg.accounttransfer.paymentTypeId.cannot.be.blank", "The parameter paymentTypeId is mandatory when payment details are provided.", rawPaymentTypeID)
	}
}

// --- Helper Functions ---

func checkUnsupportedParameters(payload map[string]any, allowed map[string]struct{}) error {
	var unsupported []string
	for key := range payload {
		if _, ok := allowed[key]; !ok {
			unsupported = append(unsupported, key)
		}
	}
	if len(unsupported) > 0 {
		return fmt.Errorf("unsupported parameter(s): %s", strings.Join(unsupported, ", "))
	}
	return nil
}

func validateFineractDate(rawDate, rawFormat string) error {
	layout := time.DateOnly
	if strings.TrimSpace(rawFormat) != "" {
		replacer := strings.NewReplacer(
			"yyyy", "2006",
			"yy", "06",
			"MMMM", "January",
			"MMM", "Jan",
			"MM", "01",
			"M", "1",
			"dd", "02",
			"d", "2",
		)
		layout = replacer.Replace(rawFormat)
	}
	_, err := time.Parse(layout, strings.TrimSpace(rawDate))
	return err
}

func validateOffsetTime(rawTime string) error {
	layouts := []string{
		"15:04:05Z07:00",
		"15:04:05.999999999Z07:00",
		"15:04Z07:00",
	}
	trimmed := strings.TrimSpace(rawTime)
	for _, layout := range layouts {
		if _, err := time.Parse(layout, trimmed); err == nil {
			return nil
		}
	}
	return fmt.Errorf("invalid offset time: %s", rawTime)
}

func parseNumericAmount(val any) (float64, bool) {
	switch n := val.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case string:
		var f float64
		_, err := fmt.Sscanf(strings.TrimSpace(n), "%f", &f)
		return f, err == nil
	default:
		return 0, false
	}
}

func parsePositiveInt64(val any) (int64, bool) {
	switch n := val.(type) {
	case float64:
		return int64(n), n == float64(int64(n)) && n > 0
	case int:
		return int64(n), n > 0
	case int64:
		return n, n > 0
	case string:
		var id int64
		_, err := fmt.Sscanf(strings.TrimSpace(n), "%d", &id)
		return id, err == nil && id > 0
	default:
		return 0, false
	}
}
