package domain

import (
	configurationallowedvalues "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/allowedvalues"
	configurationdata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/data"
)

// AllowedValues is the allowed-values descriptor shared with the validator.
type AllowedValues = configurationallowedvalues.AllowedValues

var (
	ChargeAccrualDateAllowedValues                                              = configurationallowedvalues.ChargeAccrualDateAllowedValues
	NextPaymentDueDateAllowedValues                                             = configurationallowedvalues.NextPaymentDueDateAllowedValues
	WclChargeAccrualTimeAllowedValues                                           = configurationallowedvalues.WclChargeAccrualTimeAllowedValues
	PlChargeAccrualTimeAllowedValues                                            = configurationallowedvalues.PlChargeAccrualTimeAllowedValues
	OutstandingInterestStrategyAllowedValues                                    = configurationallowedvalues.OutstandingInterestStrategyAllowedValues
	AccountMappingForPaymentTypeAllowedValues                                   = configurationallowedvalues.AccountMappingForPaymentTypeAllowedValues
	AccountMappingForChargeAllowedValues                                        = configurationallowedvalues.AccountMappingForChargeAllowedValues
	AllowedLoanStatusesForExternalAssetTransferAllowedValues                    = configurationallowedvalues.AllowedLoanStatusesForExternalAssetTransferAllowedValues
	AllowedLoanStatusesOfDelayedSettlementForExternalAssetTransferAllowedValues = configurationallowedvalues.AllowedLoanStatusesOfDelayedSettlementForExternalAssetTransferAllowedValues
)

// AllAllowedValues returns all restricted configurations.
func AllAllowedValues() []*AllowedValues {
	return configurationallowedvalues.AllAllowedValues()
}

// FindGlobalConfigurationAllowedValues returns the allowed values for the given config name, or nil
// if the configuration is not restricted.
func FindGlobalConfigurationAllowedValues(configName string) (*AllowedValues, error) {
	return configurationallowedvalues.FindGlobalConfigurationAllowedValues(configName)
}

// WithAllowedValues fills in the allowed values of a restricted configuration;
// leaves the data untouched otherwise.
func WithAllowedValues(data *configurationdata.GlobalConfigurationPropertyData) *configurationdata.GlobalConfigurationPropertyData {
	if allowedValues, ok := configurationallowedvalues.FindGlobalConfigurationAllowedValues(data.Name); ok != nil && allowedValues != nil {
		data.AllowedValues = allowedValues.Values()
		data.MultipleValuesAllowed = allowedValues.MultipleValuesAllowed()
	}
	return data
}
