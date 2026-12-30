package service

import (
	configurationconstants "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/constants"
	configurationexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/exception"
	securityexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/security/exception"
	"strings"

	configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"
	configurationdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/domain"
	coreapi "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/api"
	"github.com/jbkolaka/fineract-go/fineract-common/query"
	"github.com/jbkolaka/fineract-go/fineract-common/query/loan"
	"github.com/jbkolaka/fineract-go/fineract-common/query/savings"
	"github.com/jbkolaka/fineract-go/fineract-common/query/share"
)

// GlobalConfigurationPropertyUpdateService updates a global configuration property.
type GlobalConfigurationPropertyUpdateService struct {
	queryFactory                     *query.SQLQueryFactory
	globalConfigurationDataValidator *configurationdata.GlobalConfigurationDataValidator
}

func NewGlobalConfigurationPropertyUpdateService(
	queryFactory *query.SQLQueryFactory,
	globalConfigurationDataValidator *configurationdata.GlobalConfigurationDataValidator,
) *GlobalConfigurationPropertyUpdateService {
	return &GlobalConfigurationPropertyUpdateService{
		queryFactory:                     queryFactory,
		globalConfigurationDataValidator: globalConfigurationDataValidator,
	}
}

func (s *GlobalConfigurationPropertyUpdateService) Update(property *configurationdomain.GlobalConfigurationProperty, command *coreapi.JsonCommand) (map[string]interface{}, error) {
	actualChanges := make(map[string]interface{}, 7)

	if property.IsTrapDoor() && s.isAnyProductAlreadyCreated() {
		return nil, configurationexception.NewGlobalConfigurationPropertyCannotBeModfied(property.ID)
	}

	// after the trap door check, so a locked configuration is reported as such rather than as a bad value
	if err := s.globalConfigurationDataValidator.ValidateAllowedValues(command, property.Name); err != nil {
		return nil, err
	}

	const enabledParamName = "enabled"
	if command.IsChangeInBooleanParameterNamed(enabledParamName, property.Enabled) {
		newValue := command.BooleanPrimitiveValueOfParameterNamed(enabledParamName)
		actualChanges[enabledParamName] = newValue
		property.SetEnabled(newValue)
	}

	const valueParamName = "value"
	previousValue := property.Value
	if command.IsChangeInLongParameterNamed(valueParamName, property.Value) {
		newValue := command.LongValueOfParameterNamed(valueParamName)
		actualChanges[valueParamName] = newValue
		property.SetValue(newValue)
	}

	const dateValueParamName = "dateValue"
	if command.IsChangeInDateParameterNamed(dateValueParamName, property.DateValue) {
		newDateValue := command.LocalDateValueOfParameterNamed(dateValueParamName)
		actualChanges[dateValueParamName] = newDateValue
		property.SetDateValue(newDateValue)
	}

	const stringValueParamName = "stringValue"
	if command.ParameterExists(stringValueParamName) {
		requestedStringValue := command.StringValueOfParameterNamed(stringValueParamName)
		var newStringValue string
		if allowedValues, err := configurationdomain.FindGlobalConfigurationAllowedValues(property.Name); err == nil && allowedValues != nil {
			if requestedStringValue != nil {
				if canonicalized := allowedValues.Canonicalize(requestedStringValue); canonicalized != nil {
					newStringValue = *canonicalized
				} else {
					newStringValue = *requestedStringValue
				}
			}
		} else if requestedStringValue != nil {
			newStringValue = *requestedStringValue
		}
		if property.StringValue == nil || *property.StringValue != newStringValue {
			actualChanges[stringValueParamName] = newStringValue
			property.SetStringValue(&newStringValue)
		}
	}

	const passwordPropertyName = configurationconstants.ForcePasswordResetDays
	if strings.EqualFold(property.Name, passwordPropertyName) {
		if (property.Enabled && command.HasParameter(valueParamName) && (property.Value != nil && *property.Value == 0)) ||
			(property.Enabled && !command.HasParameter(valueParamName) && (previousValue != nil && *previousValue == 0)) {
			return nil, securityexception.NewForcePasswordResetException()
		}
	}

	return actualChanges, nil
}

func (s *GlobalConfigurationPropertyUpdateService) isAnyProductAlreadyCreated() bool {
	productsExist := query.SQLExpressionsSelectOne().From(loan.MLoan).Exists().
		Or(query.SQLExpressionsSelectOne().From(savings.MSavingsAccount).Exists()).
		Or(query.SQLExpressionsSelectOne().From(share.MShareAccount).Exists())
	value, err := s.queryFactory.Select(productsExist.As("products_exist")).FetchOne()
	if err != nil || value == nil {
		return false
	}
	return true
}
