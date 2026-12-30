package domain

// NextPaymentDueDateConfig enumerates the allowed string values for the
// next-payment-due-date configuration.
type NextPaymentDueDateConfig struct {
	value string
}

var (
	NextPaymentDueDateConfigEarliestUnpaidDate = NextPaymentDueDateConfig{value: "earliest-unpaid-date"}
	NextPaymentDueDateConfigNextUnpaidDueDate  = NextPaymentDueDateConfig{value: "next-unpaid-due-date"}
)

func (c NextPaymentDueDateConfig) GetValue() string { return c.value }
