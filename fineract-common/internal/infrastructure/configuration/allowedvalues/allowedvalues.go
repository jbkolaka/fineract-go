package allowedvalues

import (
	"strings"

	configurationconstants "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/constants"
	configurationexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/configuration/exception"
	loandomain "github.com/jbkolaka/fineract-go/fineract-common/internal/portfolio/loanaccount/domain"
)

const allowedValuesSeparator = ","

// GlobalConfigurationAllowedValues is the registry of the global configurations
// whose stringValue is restricted to a fixed set of values. Values are matched
// case-insensitively, and the update API stores them in their canonical spelling.
type GlobalConfigurationAllowedValues struct{}

var (
	ChargeAccrualDateAllowedValues = newAllowedValues[string](
		configurationconstants.ChargeAccrualDate, []string{"due-date", "submitted-date"}, false, []string{"due-date"})
	NextPaymentDueDateAllowedValues = newAllowedValues[string](
		configurationconstants.NextPaymentDueDate, []string{"earliest-unpaid-date", "next-unpaid-due-date"}, false, []string{"earliest-unpaid-date"})
	WclChargeAccrualTimeAllowedValues = newAllowedValues[string](
		configurationconstants.WCLChargeAccrualTime, []string{"eod", "real-time"}, false, []string{"eod"})
	PlChargeAccrualTimeAllowedValues = newAllowedValues[string](
		configurationconstants.PlChargeAccrualTime, []string{"eod", "real-time"}, false, []string{"eod"})
	OutstandingInterestStrategyAllowedValues = newAllowedValues[string](
		configurationconstants.AssetOwnerTransferOutstandingInterestCalculationStrategy,
		[]string{"TOTAL_OUTSTANDING_INTEREST", "PAYABLE_OUTSTANDING_INTEREST"}, false, nil)
	AccountMappingForPaymentTypeAllowedValues = newAllowedValues[string](
		configurationconstants.AccountMappingForPaymentType, []string{"Asset", "Liability", "Expense"}, true, []string{"Asset"})
	AccountMappingForChargeAllowedValues = newAllowedValues[string](
		configurationconstants.AccountMappingForCharge, []string{"Income", "Liability", "Expense"}, true, []string{"Income"})
	AllowedLoanStatusesForExternalAssetTransferAllowedValues = loanStatusesAllowedValues(
		configurationconstants.AllowedLoanStatusesForExternalAssetTransfer)
	AllowedLoanStatusesOfDelayedSettlementForExternalAssetTransferAllowedValues = loanStatusesAllowedValues(
		configurationconstants.AllowedLoanStatusesOfDelayedSettlementForExternalAssetTransfer)
)

var allAllowedValues = []*AllowedValues{
	ChargeAccrualDateAllowedValues,
	NextPaymentDueDateAllowedValues,
	WclChargeAccrualTimeAllowedValues,
	PlChargeAccrualTimeAllowedValues,
	OutstandingInterestStrategyAllowedValues,
	AccountMappingForPaymentTypeAllowedValues,
	AccountMappingForChargeAllowedValues,
	AllowedLoanStatusesForExternalAssetTransferAllowedValues,
	AllowedLoanStatusesOfDelayedSettlementForExternalAssetTransferAllowedValues,
}

var allowedValuesByConfigName = func() map[string]*AllowedValues {
	m := make(map[string]*AllowedValues, len(allAllowedValues))
	for _, v := range allAllowedValues {
		m[v.ConfigName()] = v
	}
	return m
}()

// FindAllowedValues returns the allowed values for the given config name, or nil
// if the configuration is not restricted.
func FindGlobalConfigurationAllowedValues(configName string) (*AllowedValues, error) {
	return allowedValuesByConfigName[configName], nil
}

// AllowedValues describes one restricted global configuration: its allowed
// constants, and how a stored value is resolved.
type AllowedValues struct {
	configName            string
	values                []string
	multipleValuesAllowed bool
	defaults              []string
}

func newAllowedValues[T any](configName string, values []string, multipleValuesAllowed bool, defaults []string) *AllowedValues {
	return &AllowedValues{
		configName:            configName,
		values:                values,
		multipleValuesAllowed: multipleValuesAllowed,
		defaults:              defaults,
	}
}

func loanStatusesAllowedValues(configName string) *AllowedValues {
	var values []string
	for _, s := range loandomain.AllLoanStatuses() {
		if s != loandomain.LoanStatusInvalid {
			values = append(values, s.Name())
		}
	}
	return newAllowedValues[string](configName, values, true, nil)
}

func (a *AllowedValues) ConfigName() string { return a.configName }

func (a *AllowedValues) Values() []string { return a.values }

func (a *AllowedValues) MultipleValuesAllowed() bool { return a.multipleValuesAllowed }

func (a *AllowedValues) HasDefault() bool { return len(a.defaults) > 0 }

func (a *AllowedValues) DefaultValue() string {
	return strings.Join(a.defaults, allowedValuesSeparator)
}

// Elements splits a raw config value into its trimmed elements; a single-value
// config always yields one element.
func (a *AllowedValues) Elements(rawValue *string) []string {
	if rawValue == nil {
		return nil
	}
	var elements []string
	if a.multipleValuesAllowed {
		elements = strings.Split(*rawValue, allowedValuesSeparator)
	} else {
		elements = []string{*rawValue}
	}
	result := make([]string, 0, len(elements))
	for _, e := range elements {
		result = append(result, strings.TrimSpace(e))
	}
	return result
}

// ConstantOf is the only place where an element is matched against the allowed
// values.
func (a *AllowedValues) ConstantOf(element string) (string, bool) {
	trimmed := strings.TrimSpace(element)
	for _, v := range a.values {
		if strings.EqualFold(v, trimmed) {
			return v, true
		}
	}
	return "", false
}

func (a *AllowedValues) IsAllowed(rawValue *string) bool {
	elements := a.Elements(rawValue)
	if len(elements) == 0 {
		return false
	}
	for _, element := range elements {
		if _, ok := a.ConstantOf(element); !ok {
			return false
		}
	}
	return true
}

// Canonicalize rewrites a raw config value with the canonical spelling of each
// element, dropping duplicates. Elements that are not allowed are kept as they
// are.
func (a *AllowedValues) Canonicalize(rawValue *string) *string {
	if rawValue == nil {
		return nil
	}
	seen := make(map[string]struct{})
	var result []string
	for _, element := range a.Elements(rawValue) {
		canonical := element
		if v, ok := a.ConstantOf(element); ok {
			canonical = v
		}
		if _, dup := seen[canonical]; dup {
			continue
		}
		seen[canonical] = struct{}{}
		result = append(result, canonical)
	}
	joined := strings.Join(result, allowedValuesSeparator)
	return &joined
}

// ResolveAll returns the canonical values of a stored value, or the defaults if
// it is blank or any element is not allowed.
func (a *AllowedValues) ResolveAll(storedValue *string) ([]string, error) {
	if !a.IsAllowed(storedValue) {
		if !a.HasDefault() {
			stored := ""
			if storedValue != nil {
				stored = *storedValue
			}
			return nil, configurationexception.NewGlobalConfigurationPropertyValueNotAllowedException(a.configName, stored, a.values)
		}
		return a.defaults, nil
	}
	seen := make(map[string]struct{})
	var result []string
	for _, element := range a.Elements(storedValue) {
		canonical, _ := a.ConstantOf(element)
		if _, dup := seen[canonical]; dup {
			continue
		}
		seen[canonical] = struct{}{}
		result = append(result, canonical)
	}
	return result, nil
}

// Resolve returns the single canonical value of a stored value, or the default
// if it is blank or not allowed.
func (a *AllowedValues) Resolve(storedValue *string) (string, error) {
	values, err := a.ResolveAll(storedValue)
	if err != nil {
		return "", err
	}
	return values[0], nil
}

// ResolveValue returns the canonical form of a stored value, or the default
// value if it is blank or not allowed.
func (a *AllowedValues) ResolveValue(storedValue *string) (string, error) {
	values, err := a.ResolveAll(storedValue)
	if err != nil {
		return "", err
	}
	return strings.Join(values, allowedValuesSeparator), nil
}

// AllAllowedValues returns the registry entries in deterministic order.
func AllAllowedValues() []*AllowedValues {
	out := make([]*AllowedValues, len(allAllowedValues))
	copy(out, allAllowedValues)
	return out
}
