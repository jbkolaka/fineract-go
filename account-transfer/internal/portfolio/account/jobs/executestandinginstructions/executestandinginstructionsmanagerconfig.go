// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/jobs/executestandinginstructions/ExecuteStandingInstructionsManagerConfig.java
package executestandinginstructions

import (
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/service"
)

// ExecuteStandingInstructionsManagerConfig mirrors
// org.apache.fineract.portfolio.account.jobs.executestandinginstructions.ExecuteStandingInstructionsManagerConfig.
type ExecuteStandingInstructionsManagerConfig struct {
	PropertyService                PropertyService
	StandingInstructionReadService service.StandingInstructionReadService
}

// NewExecuteStandingInstructionsManagerConfig constructs manager job configuration.
func NewExecuteStandingInstructionsManagerConfig(
	propertyService PropertyService,
	readService service.StandingInstructionReadService,
) *ExecuteStandingInstructionsManagerConfig {
	return &ExecuteStandingInstructionsManagerConfig{
		PropertyService:                propertyService,
		StandingInstructionReadService: readService,
	}
}

// StandingInstructionPartitioner builds the partitioner for the execute standing instructions job.
func (c *ExecuteStandingInstructionsManagerConfig) StandingInstructionPartitioner() *StandingInstructionPartitioner {
	return NewStandingInstructionPartitioner(c.PropertyService, c.StandingInstructionReadService)
}

// PollIntervalMs returns the manager step poll interval in milliseconds.
func (c *ExecuteStandingInstructionsManagerConfig) PollIntervalMs() int64 {
	return c.PropertyService.GetPollIntervalMs(JobName)
}
