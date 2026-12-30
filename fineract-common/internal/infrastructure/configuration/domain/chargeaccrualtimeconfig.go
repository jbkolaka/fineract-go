package domain

// ChargeAccrualTimeConfig enumerates the allowed string values for the
// charge-accrual-time configurations.
type ChargeAccrualTimeConfig struct {
	value string
}

var (
	ChargeAccrualTimeConfigEOD      = ChargeAccrualTimeConfig{value: "eod"}
	ChargeAccrualTimeConfigRealTime = ChargeAccrualTimeConfig{value: "real-time"}
)

func (c ChargeAccrualTimeConfig) GetValue() string { return c.value }
