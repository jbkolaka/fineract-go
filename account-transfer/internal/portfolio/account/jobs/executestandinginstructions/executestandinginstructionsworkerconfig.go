// Source: fineract-provider/src/main/java/org/apache/fineract/portfolio/account/jobs/executestandinginstructions/ExecuteStandingInstructionsWorkerConfig.java
package executestandinginstructions

import (
	"time"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/service"
)

// ExecuteStandingInstructionsWorkerConfig mirrors
// org.apache.fineract.portfolio.account.jobs.executestandinginstructions.ExecuteStandingInstructionsWorkerConfig.
type ExecuteStandingInstructionsWorkerConfig struct {
	PropertyService                     PropertyService
	StandingInstructionReadService      service.StandingInstructionReadService
	StandingInstructionExecutionService service.StandingInstructionExecutionService
	SavingsBalanceProvider              SavingsBalanceProvider
	BusinessDate                        func() time.Time
	SetActionContext                    ActionContextSetter
}

// StandingInstructionItemReader constructs a reader sized to the configured chunk size.
func (c *ExecuteStandingInstructionsWorkerConfig) StandingInstructionItemReader() *StandingInstructionItemReader {
	return NewStandingInstructionItemReader(c.PropertyService.GetChunkSize(JobName), c.StandingInstructionReadService)
}

// StandingInstructionItemProcessor constructs the standing instruction processor.
func (c *ExecuteStandingInstructionsWorkerConfig) StandingInstructionItemProcessor() *StandingInstructionItemProcessor {
	return NewStandingInstructionItemProcessor(c.StandingInstructionReadService, c.BusinessDate)
}

// StandingInstructionItemWriter constructs the standing instruction writer.
func (c *ExecuteStandingInstructionsWorkerConfig) StandingInstructionItemWriter() *StandingInstructionItemWriter {
	return NewStandingInstructionItemWriter(c.StandingInstructionExecutionService, c.SavingsBalanceProvider)
}

// StandingInstructionItemListener constructs the skip listener.
func (c *ExecuteStandingInstructionsWorkerConfig) StandingInstructionItemListener() *StandingInstructionItemListener {
	return NewStandingInstructionItemListener(c.StandingInstructionExecutionService)
}

// StandingInstructionSkipPolicy constructs the skip policy.
func (c *ExecuteStandingInstructionsWorkerConfig) StandingInstructionSkipPolicy() *StandingInstructionSkipPolicy {
	return NewStandingInstructionSkipPolicy()
}

// StandingInstructionBusinessDateListener constructs the business date listener.
func (c *ExecuteStandingInstructionsWorkerConfig) StandingInstructionBusinessDateListener() *StandingInstructionBusinessDateListener {
	return NewStandingInstructionBusinessDateListener(c.SetActionContext)
}
