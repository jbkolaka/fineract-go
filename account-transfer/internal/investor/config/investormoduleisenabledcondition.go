package config

// InvestorModuleIsEnabledCondition checks whether the investor module is enabled
// in the Fineract properties.
//
// In Java this is a Spring @Condition subclass used with @Conditional(...) to
// gate bean registration. Go has no annotation-based conditions, so this is a
// plain predicate you call when wiring routes/beans.
type InvestorModuleIsEnabledCondition struct{}

func (c *InvestorModuleIsEnabledCondition) Matches(properties *finconfig.FineractProperties) bool {
	return properties.Module().Investor().IsEnabled()
}
