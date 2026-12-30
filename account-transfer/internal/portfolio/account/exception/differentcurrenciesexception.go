package exception

import "fmt"

type DifferentCurrenciesException struct {
	Code    string `json:"userMessageGlobalisationCode"`
	Message string `json:"defaultUserMessage"`
}

func (e *DifferentCurrenciesException) Error() string { return e.Message }

func NewDifferentCurrenciesException(currency1, currency2 string) *DifferentCurrenciesException {
	return &DifferentCurrenciesException{
		Code:    "error.msg.accounttransfer.different.currencies",
		Message: fmt.Sprintf("Trying to transfer from %s to %s", currency1, currency2),
	}
}
