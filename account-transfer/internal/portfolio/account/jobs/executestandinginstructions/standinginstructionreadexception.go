// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/jobs/executestandinginstructions/StandingInstructionReadException.java
package executestandinginstructions

import "fmt"

// StandingInstructionReadException indicates a page of due standing instructions
// could not be read and must fail the step rather than be skipped.
type StandingInstructionReadException struct {
	MinAccountKey int64
	MaxAccountKey int64
	Cause         error
}

// NewStandingInstructionReadException constructs a StandingInstructionReadException.
func NewStandingInstructionReadException(minAccountKey, maxAccountKey int64, cause error) *StandingInstructionReadException {
	return &StandingInstructionReadException{
		MinAccountKey: minAccountKey,
		MaxAccountKey: maxAccountKey,
		Cause:         cause,
	}
}

func (e *StandingInstructionReadException) Error() string {
	return fmt.Sprintf("Could not read due standing instructions for accounts %d..%d: %v", e.MinAccountKey, e.MaxAccountKey, e.Cause)
}

func (e *StandingInstructionReadException) Unwrap() error {
	return e.Cause
}
