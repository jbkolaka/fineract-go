// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/jobs/executestandinginstructions/StandingInstructionSkipPolicy.java
package executestandinginstructions

import "errors"

// InfrastructureError marks database or connection failures that must abort the
// step instead of being skipped per instruction.
type InfrastructureError interface {
	error
	IsInfrastructureFailure() bool
}

// StandingInstructionSkipPolicy mirrors
// org.apache.fineract.portfolio.account.jobs.executestandinginstructions.StandingInstructionSkipPolicy.
type StandingInstructionSkipPolicy struct{}

// NewStandingInstructionSkipPolicy returns a new skip policy.
func NewStandingInstructionSkipPolicy() *StandingInstructionSkipPolicy {
	return &StandingInstructionSkipPolicy{}
}

// ShouldSkip skips any error except read failures and infrastructure failures.
func (p *StandingInstructionSkipPolicy) ShouldSkip(err error, _ int64) bool {
	if err == nil {
		return false
	}
	var readErr *StandingInstructionReadException
	if errors.As(err, &readErr) {
		return false
	}
	var infraErr InfrastructureError
	if errors.As(err, &infraErr) && infraErr.IsInfrastructureFailure() {
		return false
	}
	return true
}
