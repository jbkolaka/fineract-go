package domain

// AccountMappingForPaymentTypeConfig enumerates the allowed string values for
// the account-mapping-for-payment-type configuration.
type AccountMappingForPaymentTypeConfig struct {
	value string
}

var (
	AccountMappingForPaymentTypeConfigAsset     = AccountMappingForPaymentTypeConfig{value: "Asset"}
	AccountMappingForPaymentTypeConfigLiability = AccountMappingForPaymentTypeConfig{value: "Liability"}
	AccountMappingForPaymentTypeConfigExpense   = AccountMappingForPaymentTypeConfig{value: "Expense"}
)

func (c AccountMappingForPaymentTypeConfig) GetValue() string { return c.value }
