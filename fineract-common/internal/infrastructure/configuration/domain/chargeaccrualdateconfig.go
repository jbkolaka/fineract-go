package domain

// ChargeAccrualDateConfig enumerates the allowed string values for the
// charge-accrual-date configuration.
type ChargeAccrualDateConfig struct {
	value string
}

var (
	ChargeAccrualDateConfigDueDate       = ChargeAccrualDateConfig{value: "due-date"}
	ChargeAccrualDateConfigSubmittedDate = ChargeAccrualDateConfig{value: "submitted-date"}
)

func (c ChargeAccrualDateConfig) GetValue() string { return c.value }
