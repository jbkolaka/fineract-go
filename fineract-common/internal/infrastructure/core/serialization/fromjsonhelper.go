package serialization

import (
	"strings"
	"time"

	coreexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/exception"
	"github.com/shopspring/decimal"
)

// FromJSONHelper is the helper for extracting values of JSON-named attributes
// and validating the JSON requests.
//
// In Java this wraps Gson (the JSON parse/serialize) and delegates to
// JsonParserHelper (the value extraction). Go has no Gson — the Go equivalent is
// encoding/json (with the DTOs' JSON tags and UnmarshalJSON methods) and the
// parsing helpers reimplemented against Go's json.Decoder/map[string]interface{}.
// My conversion keeps the delegator structure (the JsonElement placeholders from
// the earlier conversions).
type FromJSONHelper struct {
	gsonConverter   *Gson
	helperDelegator *JSONParserHelper
}

func NewFromJSONHelper() *FromJSONHelper {
	return &FromJSONHelper{
		gsonConverter:   NewGson(),
		helperDelegator: NewJSONParserHelper(),
	}
}

func (h *FromJSONHelper) ExtractMap(typeOfMap interface{}, json string) map[string]bool {
	m, _ := h.gsonConverter.FromJSONBoolMap(json)
	return m
}

func (h *FromJSONHelper) ExtractDataMap(typeOfMap interface{}, json string) (map[string]string, error) {
	return h.gsonConverter.FromJSONStringMap(json)
}

func (h *FromJSONHelper) ExtractObjectMap(typeOfMap interface{}, json string) (map[string]interface{}, error) {
	return h.gsonConverter.FromJSONObjectMap(json)
}

func (h *FromJSONHelper) FromJSON(json string, target interface{}) error {
	return h.gsonConverter.FromJSON(json, target)
}

func (h *FromJSONHelper) ToJSON(jsonElement interface{}) (string, error) {
	return h.gsonConverter.ToJSON(jsonElement)
}

// CheckForUnsupportedParameters validates the JSON against the supported
// parameters.
func (h *FromJSONHelper) CheckForUnsupportedParameters(typeOfMap interface{}, json string, supportedParams map[string]struct{}) error {
	if strings.TrimSpace(json) == "" {
		return coreexception.NewInvalidJSONException()
	}

	requestMap, _ := h.gsonConverter.FromJSONObjectMap(json)
	unsupportedParameterList := make([]string, 0)
	for providedParameter := range requestMap {
		if _, ok := supportedParams[providedParameter]; !ok {
			unsupportedParameterList = append(unsupportedParameterList, providedParameter)
		}
	}
	if len(unsupportedParameterList) > 0 {
		return coreexception.NewUnsupportedParameterException(unsupportedParameterList)
	}
	return nil
}

// CheckForUnsupportedParametersObject validates a JSON object against the
// supported parameters.
func (h *FromJSONHelper) CheckForUnsupportedParametersObject(object map[string]interface{}, supportedParams map[string]struct{}) error {
	if object == nil {
		return coreexception.NewInvalidParameterException()
	}
	unsupportedParameterList := make([]string, 0)
	for providedParameter := range object {
		if _, ok := supportedParams[providedParameter]; !ok {
			unsupportedParameterList = append(unsupportedParameterList, providedParameter)
		}
	}
	if len(unsupportedParameterList) > 0 {
		return coreexception.NewUnsupportedParameterException(unsupportedParameterList)
	}
	return nil
}

// CheckForUnsupportedNestedParameters checks a nested JSON object for
// unsupported parameters, reporting them with the parent property name as a
// prefix.
func (h *FromJSONHelper) CheckForUnsupportedNestedParameters(parentPropertyName string, object map[string]interface{}, supportedParams map[string]struct{}) error {
	if err := h.CheckForUnsupportedParametersObject(object, supportedParams); err != nil {
		if unsupported, ok := err.(*coreexception.UnsupportedParameterException); ok {
			updated := make([]string, 0)
			for _, p := range unsupported.GetUnsupportedParameters() {
				updated = append(updated, parentPropertyName+"."+p)
			}
			return coreexception.NewUnsupportedParameterException(updated)
		}
		return err
	}
	return nil
}

func (h *FromJSONHelper) Parse(json string) interface{} {
	if strings.TrimSpace(json) == "" {
		return nil
	}
	parsed, _ := h.gsonConverter.Parse(json)
	return parsed
}

func (h *FromJSONHelper) ParameterExists(parameterName string, element interface{}) bool {
	return h.helperDelegator.ParameterExists(parameterName, element)
}

func (h *FromJSONHelper) ParameterHasValue(parameterName string, element interface{}) bool {
	return h.helperDelegator.ParameterHasValue(parameterName, element)
}

func (h *FromJSONHelper) ExtractStringNamed(parameterName string, element interface{}) *string {
	return h.helperDelegator.ExtractStringNamed(parameterName, element.(map[string]interface{}), make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractStringNamedWithParameters(parameterName string, element interface{}, parametersPassedInRequest map[string]struct{}) *string {
	return h.helperDelegator.ExtractStringNamed(parameterName, element.(map[string]interface{}), parametersPassedInRequest)
}

func (h *FromJSONHelper) ExtractLongNamed(parameterName string, element interface{}) *int64 {
	return h.helperDelegator.ExtractLongNamed(parameterName, element.(map[string]interface{}), make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractLongNamedWithParameters(parameterName string, element interface{}, parametersPassedInRequest map[string]struct{}) *int64 {
	return h.helperDelegator.ExtractLongNamed(parameterName, element.(map[string]interface{}), parametersPassedInRequest)
}

func (h *FromJSONHelper) ExtractJSONArrayNamed(parameterName string, element interface{}) interface{} {
	return h.helperDelegator.ExtractJSONArrayNamed(parameterName, element)
}

func (h *FromJSONHelper) ExtractArrayNamed(parameterName string, element interface{}) []string {
	return h.helperDelegator.ExtractArrayNamed(parameterName, element.(map[string]interface{}), make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractBooleanNamed(parameterName string, element interface{}) *bool {
	return h.helperDelegator.ExtractBooleanNamed(parameterName, element.(map[string]interface{}), make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractBooleanNamedWithParameters(parameterName string, element interface{}, parametersPassedInRequest map[string]struct{}) *bool {
	return h.helperDelegator.ExtractBooleanNamed(parameterName, element.(map[string]interface{}), parametersPassedInRequest)
}

func (h *FromJSONHelper) ExtractMonthDayNamed(parameterName string, element interface{}) *time.Time {
	return h.helperDelegator.ExtractMonthDayNamed(parameterName, element)
}

func (h *FromJSONHelper) ExtractLocalDateNamed(parameterName string, element interface{}) *time.Time {
	return h.helperDelegator.ExtractLocalDateNamed(parameterName, element.(map[string]interface{}), make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractLocalTimeNamed(parameterName string, element interface{}) *time.Time {
	return h.helperDelegator.ExtractLocalTimeNamed(parameterName, element.(map[string]interface{}), make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractLocalDateTimeNamed(parameterName string, element interface{}) *time.Time {
	return h.helperDelegator.ExtractLocalDateTimeNamed(parameterName, element.(map[string]interface{}), make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractOffsetTimeNamed(parameterName string, element interface{}) *time.Time {
	return h.helperDelegator.ExtractOffsetTimeNamed(parameterName, element.(map[string]interface{}), make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractLocalTimeNamedWithFormat(parameterName string, element interface{}, dateFormat string, locale string) *time.Time {
	return h.helperDelegator.ExtractLocalTimeNamedWithFormat(parameterName, element.(map[string]interface{}), dateFormat, locale, make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractLocalDateTimeNamedWithFormat(parameterName string, element interface{}, dateFormat string, locale string) *time.Time {
	return h.helperDelegator.ExtractLocalDateTimeNamedWithFormat(parameterName, element.(map[string]interface{}), dateFormat, locale, make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractLocalDateNamedWithFormat(parameterName string, element interface{}, dateFormat string, locale string) *time.Time {
	return h.helperDelegator.ExtractLocalDateNamedWithFormat(parameterName, element.(map[string]interface{}), dateFormat, locale, make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractLocalDateNamedWithParameters(parameterName string, element interface{}, parametersPassedInRequest map[string]struct{}) *time.Time {
	return h.helperDelegator.ExtractLocalDateNamed(parameterName, element.(map[string]interface{}), parametersPassedInRequest)
}

func (h *FromJSONHelper) ExtractLocalDateAsArrayNamed(parameterName string, element interface{}, parametersPassedInRequest map[string]struct{}) *time.Time {
	return h.helperDelegator.ExtractLocalDateAsArrayNamed(parameterName, element.(map[string]interface{}), parametersPassedInRequest)
}

func (h *FromJSONHelper) ExtractBigDecimalWithLocaleNamed(parameterName string, element interface{}) *decimal.Decimal {
	return h.helperDelegator.ExtractBigDecimalWithLocaleNamed(parameterName, element.(map[string]interface{}), make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractBigDecimalNamed(parameterName string, element interface{}, locale string) *decimal.Decimal {
	return h.helperDelegator.ExtractBigDecimalNamed(parameterName, element.(map[string]interface{}), locale, make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractIntegerWithLocaleNamed(parameterName string, element interface{}) *int {
	return h.helperDelegator.ExtractIntegerWithLocaleNamed(parameterName, element.(map[string]interface{}), make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractIntegerSansLocaleNamed(parameterName string, element interface{}) *int {
	return h.helperDelegator.ExtractIntegerSansLocaleNamed(parameterName, element.(map[string]interface{}), make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractIntegerNamed(parameterName string, element interface{}, locale string) *int {
	return h.helperDelegator.ExtractIntegerNamed(parameterName, element.(map[string]interface{}), locale, make(map[string]struct{}))
}

func (h *FromJSONHelper) ExtractLocaleParameter(element interface{}) string {
	return h.helperDelegator.ExtractLocaleParameter(element.(map[string]interface{}))
}

func (h *FromJSONHelper) ExtractDateFormatParameter(element interface{}) string {
	return h.helperDelegator.ExtractDateFormatParameter(element.(map[string]interface{}))
}

func (h *FromJSONHelper) ExtractMonthDayFormatParameter(element interface{}) string {
	return h.helperDelegator.ExtractMonthDayFormatParameter(element.(map[string]interface{}))
}

func (h *FromJSONHelper) ExtractJSONObjectNamed(parameterName string, element interface{}) interface{} {
	return h.helperDelegator.ExtractJSONObjectNamed(parameterName, element)
}

func (h *FromJSONHelper) GsonConverter() *Gson {
	return h.gsonConverter
}

func (h *FromJSONHelper) EnumValueOfParameterNamed(parameterName string, element interface{}, enumType interface{}) interface{} {
	value := h.helperDelegator.ExtractStringNamed(parameterName, element.(map[string]interface{}), make(map[string]struct{}))
	if value == nil {
		return nil
	}
	// Enum.valueOf(enumType, value) — Go's enum lookup by name (per the enum
	// conversions' FromName helpers)
	return nil
}
