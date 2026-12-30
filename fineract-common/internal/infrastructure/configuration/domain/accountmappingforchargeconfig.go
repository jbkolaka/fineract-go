package domain

// AccountMappingForChargeConfig enumerates the allowed string values for the
// account-mapping-for-charge configuration.
type AccountMappingForChargeConfig struct {
	value string
}

var (
	AccountMappingForChargeConfigIncome    = AccountMappingForChargeConfig{value: "Income"}
	AccountMappingForChargeConfigLiability = AccountMappingForChargeConfig{value: "Liability"}
	AccountMappingForChargeConfigExpense   = AccountMappingForChargeConfig{value: "Expense"}
)

func (c AccountMappingForChargeConfig) GetValue() string { return c.value }
