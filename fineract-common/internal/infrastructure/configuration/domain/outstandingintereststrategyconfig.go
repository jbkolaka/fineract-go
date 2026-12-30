package domain

// OutstandingInterestStrategyConfig enumerates the allowed string values for
// the external asset transfer outstanding interest calculation strategy.
type OutstandingInterestStrategyConfig struct {
	value string
}

var (
	OutstandingInterestStrategyConfigTotalOutstandingInterest   = OutstandingInterestStrategyConfig{value: "TOTAL_OUTSTANDING_INTEREST"}
	OutstandingInterestStrategyConfigPayableOutstandingInterest = OutstandingInterestStrategyConfig{value: "PAYABLE_OUTSTANDING_INTEREST"}
)

func (c OutstandingInterestStrategyConfig) GetValue() string { return c.value }
